package eqemuserverconfig

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/Akkadius/spire/internal/logger"
	"github.com/Akkadius/spire/internal/pathmgmt"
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
	paths := pathmgmt.NewPathManagement(log)
	paths.SetServerPath(dir)
	reader := NewConfig(log, paths)

	// The reader's cache is shared across Config instances.
	previousConfig, previousTime := cachedConfig, lastModifiedTime
	cachedConfig, lastModifiedTime = nil, time.Time{}
	t.Cleanup(func() { cachedConfig, lastModifiedTime = previousConfig, previousTime })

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
