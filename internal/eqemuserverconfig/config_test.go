package eqemuserverconfig

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/Akkadius/spire/internal/logger"
	"github.com/Akkadius/spire/internal/pathmgmt"
	"github.com/Akkadius/spire/internal/spireconfig"
)

func TestGetPreservesTitaniumConfig(t *testing.T) {
	const original = `{
  "server": {
    "world": {"shortname": "titanium"},
    "disable_config_checks": true,
    "launcher": {"exe": "./bin/zone"}
  }
}
`
	dir := t.TempDir()
	path := filepath.Join(dir, "eqemu_config.json")
	if err := os.WriteFile(path, []byte(original), 0600); err != nil {
		t.Fatal(err)
	}

	log := logger.NewAppLogger()
	paths := pathmgmt.NewPathManagement(spireconfig.Config{EQEmuConfigPath: path})
	reader := NewConfig(log, paths)

	for read := 1; read <= 2; read++ {
		cfg, err := reader.Get()
		if err != nil {
			t.Fatal(err)
		}
		if cfg.Server.World.Shortname != "titanium" {
			t.Fatalf("read %d: got world shortname %q", read, cfg.Server.World.Shortname)
		}
		if cfg.WebAdmin == nil || cfg.WebAdmin.Launcher == nil || cfg.WebAdmin.Launcher.MinZoneProcesses != 10 {
			t.Fatalf("read %d: missing launcher defaults", read)
		}
		data, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		if string(data) != original {
			t.Fatalf("read %d changed eqemu_config.json on disk", read)
		}
	}
}

func TestSaveUsesConfiguredFilename(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "titanium.json")
	paths := pathmgmt.NewPathManagement(spireconfig.Config{EQEmuConfigPath: path})
	writer := NewConfig(logger.NewAppLogger(), paths)

	if err := writer.Save(EQEmuConfigJson{}); err != nil {
		t.Fatal(err)
	}
	if !writer.Exists() {
		t.Fatalf("expected config at %s", path)
	}
	if _, err := os.Stat(filepath.Join(dir, "eqemu_config.json")); !os.IsNotExist(err) {
		t.Fatalf("unexpected default config: %v", err)
	}
}

func TestGetKeepsInstanceCachesSeparate(t *testing.T) {
	stamp := time.Unix(1700000000, 0)
	for _, name := range []string{"first", "second"} {
		path := filepath.Join(t.TempDir(), "eqemu_config.json")
		if err := os.WriteFile(path, []byte(`{"server":{"world":{"shortname":"`+name+`"}}}`), 0600); err != nil {
			t.Fatal(err)
		}
		if err := os.Chtimes(path, stamp, stamp); err != nil {
			t.Fatal(err)
		}
		paths := pathmgmt.NewPathManagement(spireconfig.Config{EQEmuConfigPath: path})
		cfg, err := NewConfig(logger.NewAppLogger(), paths).Get()
		if err != nil || cfg.Server.World.Shortname != name {
			t.Fatalf("instance %s: got %q, %v", name, cfg.Server.World.Shortname, err)
		}
	}
}
