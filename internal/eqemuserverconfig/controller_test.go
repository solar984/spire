package eqemuserverconfig

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/Akkadius/spire/internal/logger"
	"github.com/Akkadius/spire/internal/pathmgmt"
	"github.com/Akkadius/spire/internal/spireconfig"
	"github.com/labstack/echo/v4"
)

func TestSavingLauncherOptionsPreservesRunFlag(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	dir := filepath.Join(home, "spire")
	if err := os.Mkdir(dir, 0700); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(dir, "spire_config.json")
	instance := `{"launcher_start":true,"launcher":{"future":9007199254740993,"run_ucs":false},"quests":{"future":true},"encryption_key":"` + strings.Repeat("ab", 32) + `"}`
	if err := os.WriteFile(path, []byte(instance), 0600); err != nil {
		t.Fatal(err)
	}
	game := filepath.Join(home, "eqemu_config.json")
	if err := os.WriteFile(game, []byte(`{"server":{}}`), 0600); err != nil {
		t.Fatal(err)
	}
	paths := pathmgmt.NewPathManagement(spireconfig.Config{EQEmuConfigPath: game})
	controller := NewController(NewConfig(logger.NewAppLogger(), paths))
	post := func(handler echo.HandlerFunc, payload string, wantStatus int) map[string]any {
		t.Helper()
		req := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(payload))
		req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
		rec := httptest.NewRecorder()
		if err := handler(echo.New().NewContext(req, rec)); err != nil {
			t.Fatal(err)
		}
		if rec.Code != wantStatus {
			t.Fatalf("got status %d, want %d: %s", rec.Code, wantStatus, rec.Body)
		}
		var response map[string]any
		if wantStatus == http.StatusOK {
			if err := json.Unmarshal(rec.Body.Bytes(), &response); err != nil {
				t.Fatal(err)
			}
			if _, ok := response["encryption_key"]; ok {
				t.Fatal("returned private config")
			}
		}
		return response
	}
	response := post(controller.saveLauncherConfig, `{"spireLauncherStart":false,"minZoneProcesses":3,"staticZones":"qeynos, halas,qeynos"}`, 200)
	if response["spireLauncherStart"] != true || response["minZoneProcesses"] != float64(3) || response["staticZones"] != "qeynos,halas" || response["runUcs"] != false {
		t.Fatal("unexpected launcher options", response)
	}
	response = post(controller.saveQuestConfig, `{"hot_reload":false}`, 200)
	if response["hot_reload"] != false {
		t.Fatal("could not disable watcher")
	}
	post(controller.saveLauncherConfig, `{"staticZones":"","deleteLogFilesOlderThanDays":-1}`, 200)
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	cfg, err := spireconfig.Load()
	if err != nil || !cfg.LauncherStart || cfg.Launcher.RunUcs || cfg.Quests.HotReload || cfg.Launcher.MinZoneProcesses != 3 ||
		len(cfg.Launcher.StaticZones) != 0 || cfg.Launcher.DeleteLogFilesOlderThanDays != -1 || !cfg.Launcher.RunLoginserver {
		t.Fatal("lost a setting", err)
	}
	var fields struct{ Launcher, Quests map[string]json.RawMessage }
	if err := json.Unmarshal(data, &fields); err != nil {
		t.Fatal(err)
	}
	if string(fields.Launcher["future"]) != "9007199254740993" || string(fields.Quests["future"]) != "true" {
		t.Fatal("lost unknown settings")
	}
	post(controller.saveLauncherConfig, `{"minZoneProcesses":0}`, 400)
	post(controller.saveLauncherConfig, `{"runUcs":"true"}`, 400)
	post(controller.saveQuestConfig, `{}`, 400)
	after, err := os.ReadFile(path)
	if err != nil || !reflect.DeepEqual(data, after) {
		t.Fatal("invalid edit changed Spire config", err)
	}
	if data, err := os.ReadFile(game); err != nil || string(data) != `{"server":{}}` {
		t.Fatal("an options save changed the game file", err)
	}
}
