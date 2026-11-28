package eqemuserver

import (
	"context"
	"path/filepath"
	"strings"
	"time"

	"github.com/Akkadius/spire/internal/database"
	"github.com/Akkadius/spire/internal/env"
	"github.com/Akkadius/spire/internal/logger"
	"github.com/Akkadius/spire/internal/models"
	"github.com/Akkadius/spire/internal/pathmgmt"
	"github.com/Akkadius/spire/internal/rfsnotify"
	"github.com/Akkadius/spire/internal/spireconfig"
	"github.com/fsnotify/fsnotify"
)

type QuestHotReloadWatcher struct {
	logger    *logger.AppLogger
	pathmgmt  *pathmgmt.PathManagement
	serverApi *Client
	db        *database.Resolver
}

func NewQuestHotReloadWatcher(log *logger.AppLogger, paths *pathmgmt.PathManagement, client *Client, db *database.Resolver) *QuestHotReloadWatcher {
	return &QuestHotReloadWatcher{logger: log, pathmgmt: paths, serverApi: client, db: db}
}

func (l *QuestHotReloadWatcher) Run() {
	if !env.IsAppEnvLocal() {
		return
	}
	var zones []models.Zone
	_ = l.db.GetEqemuDb().Find(&zones).Error
	names := make(map[string]bool, len(zones))
	for _, z := range zones {
		names[z.ShortName.String] = true
	}
	go l.watch(context.Background(), processLoopTimer, names, l.serverApi.ReloadQuestsForZone)
}

func (l *QuestHotReloadWatcher) watch(ctx context.Context, interval time.Duration, zones map[string]bool, reload func(string) error) {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	var watcher *rfsnotify.RWatcher
	var events <-chan fsnotify.Event
	var failures <-chan error
	var root string
	pending := make(map[string]bool)
	var lastReload time.Time
	stop := func() {
		if watcher != nil {
			watcher.Close()
			watcher, events, failures = nil, nil, nil
			clear(pending)
			l.logger.Info().Any("watching", root).Msg("Stopped quest watcher")
		}
	}
	defer stop()
	refresh := func() {
		cfg, err := spireconfig.Load()
		if err != nil {
			stop()
			l.logger.Debug().Err(err).Msg("Cannot read quest watcher setting")
			return
		}
		if !cfg.Quests.HotReload {
			stop()
			return
		}
		if watcher != nil {
			return
		}
		root, err = filepath.EvalSymlinks(l.pathmgmt.GetQuestsDir())
		if err == nil {
			watcher, err = rfsnotify.NewWatcher()
			if err == nil {
				err = watcher.AddRecursive(root)
			}
		}
		if err != nil {
			stop()
			l.logger.Debug().Err(err).Msg("Cannot watch quest directory")
			return
		}
		events, failures = watcher.Events, watcher.Errors
		l.logger.Info().Any("watching", root).Msg("Started quest watcher")
	}
	refresh()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			refresh()
			// Titanium world ignores reloads less than one second apart.
			if time.Since(lastReload) <= time.Second {
				continue
			}
			for zone := range pending {
				if pending["all"] {
					zone = "all"
					clear(pending)
				} else {
					delete(pending, zone)
				}
				if err := reload(zone); err != nil {
					l.logger.Debug().Err(err).Any("zone", zone).Msg("Quest reload failed")
				} else {
					l.logger.Info().Any("zone", zone).Msg("Requested quest reload")
				}
				lastReload = time.Now()
				break
			}
		case event, ok := <-events:
			if !ok {
				stop()
				continue
			}
			if event.Op&(fsnotify.Create|fsnotify.Write) == 0 {
				continue
			}
			rel, err := filepath.Rel(root, event.Name)
			if err != nil {
				continue
			}
			folder, _, _ := strings.Cut(filepath.ToSlash(rel), "/")
			switch {
			case folder == "global" || folder == "plugins" || folder == "lua_modules":
				pending["all"] = true
			case zones[folder]:
				pending[folder] = true
			}
		case err, ok := <-failures:
			if !ok {
				stop()
				continue
			}
			l.logger.Debug().Err(err).Msg("Quest watcher error")
		}
	}
}
