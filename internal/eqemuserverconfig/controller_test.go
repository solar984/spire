package eqemuserverconfig

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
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
	instance := `{"launcher_start":true,"encryption_key":"` + strings.Repeat("ab", 32) + `"}`
	if err := os.WriteFile(path, []byte(instance), 0600); err != nil {
		t.Fatal(err)
	}
	game := filepath.Join(home, "eqemu_config.json")
	if err := os.WriteFile(game, []byte(`{"server":{}}`), 0600); err != nil {
		t.Fatal(err)
	}
	paths := pathmgmt.NewPathManagement(spireconfig.Config{EQEmuConfigPath: game})
	controller := NewController(NewConfig(logger.NewAppLogger(), paths))
	req := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(`{"spireLauncherStart":false,"minZoneProcesses":3}`))
	req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	rec := httptest.NewRecorder()
	if err := controller.saveLauncherConfig(echo.New().NewContext(req, rec)); err != nil {
		t.Fatal(err)
	}
	var response LauncherConfig
	if err := json.Unmarshal(rec.Body.Bytes(), &response); err != nil {
		t.Fatal(err)
	}
	if rec.Code != http.StatusOK || !response.SpireLauncherStart || response.MinZoneProcesses != 3 {
		t.Fatal("options response should contain the saved options and current run flag")
	}
	data, err := os.ReadFile(path)
	if err != nil || string(data) != instance {
		t.Fatalf("options save changed the instance config: %v", err)
	}
}
