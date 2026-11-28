package eqemuserver

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/Akkadius/spire/internal/logger"
	"github.com/Akkadius/spire/internal/pathmgmt"
	"github.com/Akkadius/spire/internal/spireconfig"
)

func TestQuestWatcherSameLengthEditAndToggle(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	game := filepath.Join(home, "server", "eqemu_config.json")
	roots := []string{"spire", "server/quests/qeynos", "server/quests/plugins"}
	for _, dir := range roots {
		if err := os.MkdirAll(filepath.Join(home, dir), 0700); err != nil {
			t.Fatal(err)
		}
	}
	config := `{"encryption_key":"` + strings.Repeat("ab", 32) + `"}`
	if err := os.WriteFile(filepath.Join(home, "spire", "spire_config.json"), []byte(config), 0600); err != nil {
		t.Fatal(err)
	}
	paths := pathmgmt.NewPathManagement(spireconfig.Config{EQEmuConfigPath: game})
	watcher := NewQuestHotReloadWatcher(logger.NewAppLogger(), paths, nil, nil)

	quest := filepath.Join(paths.GetQuestsDir(), "qeynos", "test.pl")
	plugin := filepath.Join(paths.GetQuestsDir(), "plugins", "shared.pl")
	write := func(path, data string) {
		t.Helper()
		if err := os.WriteFile(path, []byte(data), 0600); err != nil {
			t.Fatal(err)
		}
	}
	write(quest, "one")
	write(plugin, "one")

	ctx, cancel := context.WithCancel(context.Background())
	reloads := make(chan string, 4)
	done := make(chan struct{})
	go func() {
		defer close(done)
		watcher.watch(ctx, 20*time.Millisecond, map[string]bool{"qeynos": true}, func(zone string) error {
			reloads <- zone
			return nil
		})
	}()
	defer func() { cancel(); <-done }()

	// Repeat the write until the OS watch is installed. Every edit has the original byte length.
	expectReload := func(path, zone string) {
		t.Helper()
		timer := time.NewTimer(4 * time.Second)
		defer timer.Stop()
		for {
			write(path, "two")
			select {
			case got := <-reloads:
				if got != zone {
					t.Fatalf("got reload %q, want %q", got, zone)
				}
				return
			case <-time.After(50 * time.Millisecond):
			case <-timer.C:
				t.Fatalf("no reload for %s", path)
			}
		}
	}
	expectReload(quest, "qeynos")
	if err := spireconfig.SetQuestHotReload(false); err != nil {
		t.Fatal(err)
	}
	write(quest, "off")
	select {
	case zone := <-reloads:
		t.Fatalf("disabled watcher requested %q", zone)
	case <-time.After(1200 * time.Millisecond):
	}
	if err := spireconfig.SetQuestHotReload(true); err != nil {
		t.Fatal(err)
	}
	expectReload(plugin, "all")
}
