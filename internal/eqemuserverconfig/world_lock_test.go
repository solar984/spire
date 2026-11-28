package eqemuserverconfig

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/Akkadius/spire/internal/logger"
	"github.com/Akkadius/spire/internal/pathmgmt"
	"github.com/Akkadius/spire/internal/spireconfig"
)

func gameConfigAt(path string) *Config {
	paths := pathmgmt.NewPathManagement(spireconfig.Config{EQEmuConfigPath: path})
	return NewConfig(logger.NewAppLogger(), paths)
}

func TestWorldLockPreservesHandEdits(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "titanium.json")
	initial := "  {\r\n  \"server\": {\"world\": {\r\n    \"shortname\": \"old\"\r\n  }}}\r\n"
	if err := os.WriteFile(path, []byte(initial), 0640); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(path, 0640); err != nil {
		t.Fatal(err)
	}
	cfg := gameConfigAt(path)
	cached, err := cfg.Get()
	if err != nil || cached.Server.World.Locked {
		t.Fatal("missing lock should read as unlocked", err)
	}

	manual := strings.Replace(initial, `"old"`, `"new", "future": {"locked":true,"id":9007199254740993}`, 1)
	if err := os.WriteFile(path, []byte(manual), 0640); err != nil {
		t.Fatal(err)
	}
	check := func(expected string) {
		t.Helper()
		data, err := os.ReadFile(path)
		if err != nil || string(data) != expected {
			t.Fatalf("game config differs: %q, %v", data, err)
		}
	}
	if err := cfg.SetWorldLocked(false); err != nil {
		t.Fatal(err)
	}
	check(manual)
	if err := cfg.SetWorldLocked(true); err != nil {
		t.Fatal(err)
	}
	locked := strings.Replace(manual, `"shortname"`, "\"locked\": true,\r\n    \"shortname\"", 1)
	check(locked)
	updated, err := cfg.Get()
	if err != nil || !updated.Server.World.Locked || updated.Server.World.Shortname != "new" {
		t.Fatal("reader returned stale data", err)
	}
	if err := cfg.SetWorldLocked(false); err != nil {
		t.Fatal(err)
	}
	check(strings.Replace(locked, `"locked": true`, `"locked": false`, 1))
	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if runtime.GOOS != "windows" && info.Mode().Perm() != 0640 {
		t.Fatalf("config mode changed to %v", info.Mode())
	}
}

func TestWorldLockTitaniumValues(t *testing.T) {
	for _, tc := range []struct {
		before, after string
		locked        bool
	}{
		{`true`, `false`, true}, {`false`, `true`, false},
		{`"true"`, `"false"`, true}, {`"false"`, `"true"`, false},
		{`""`, `"true"`, false}, {`"TRUE"`, `"true"`, false},
		{`"tr\u0075e"`, `"false"`, true}, {`1`, `true`, false}, {`null`, `true`, false},
	} {
		t.Run(tc.before, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "game.json")
			game := func(value string) string {
				return `{"locked":true,"server":{"world":{"lo\u0063ked" : ` + value + ` }}}`
			}
			if err := os.WriteFile(path, []byte(game(tc.before)), 0600); err != nil {
				t.Fatal(err)
			}
			cfg := gameConfigAt(path)
			read, err := cfg.Get()
			if err != nil || bool(read.Server.World.Locked) != tc.locked {
				t.Fatalf("unexpected typed read for %s: %v", tc.before, err)
			}
			state, err := cfg.ToggleWorldLocked()
			if err != nil || state == tc.locked {
				t.Fatal("offline toggle failed", err)
			}
			data, err := os.ReadFile(path)
			if err != nil || string(data) != game(tc.after) {
				t.Fatalf("got %s, want %s", data, game(tc.after))
			}
		})
	}
}

func TestWorldLockRejectsInvalidDocuments(t *testing.T) {
	path := filepath.Join(t.TempDir(), "game.json")
	cfg := gameConfigAt(path)
	for _, bad := range []string{
		`{"server":{"world":{"locked":false}}} trailing`, `{"server":{"world":{}}`,
		`{}`, `{"server":null}`, `{"server":{"world":[]}}`, `{"server":{"world":{"locked":{}}}}`,
		`{"server":{"world":{"locked":false,"locked":true}}}`,
	} {
		if err := os.WriteFile(path, []byte(bad), 0600); err != nil {
			t.Fatal(err)
		}
		if err := cfg.SetWorldLocked(true); err == nil {
			t.Fatalf("accepted %s", bad)
		}
		data, err := os.ReadFile(path)
		if err != nil || string(data) != bad {
			t.Fatal("invalid file changed", err)
		}
	}
}

func TestWorldLockConcurrentToggles(t *testing.T) {
	path := filepath.Join(t.TempDir(), "game.json")
	if err := os.WriteFile(path, []byte(`{"server":{"world":{}}}`), 0600); err != nil {
		t.Fatal(err)
	}
	alias := path
	if runtime.GOOS != "windows" {
		alias = filepath.Join(t.TempDir(), "linked.json")
		if err := os.Symlink(path, alias); err != nil {
			t.Fatal(err)
		}
	}
	results := make(chan error, 10)
	for i := range cap(results) {
		p := path
		if i%2 == 0 {
			p = alias
		}
		go func() { _, err := gameConfigAt(p).ToggleWorldLocked(); results <- err }()
	}
	for range cap(results) {
		if err := <-results; err != nil {
			t.Fatal(err)
		}
	}
	got, err := os.ReadFile(path)
	if err != nil || string(got) != `{"server":{"world":{"locked": false}}}` {
		t.Fatalf("lost concurrent toggle: %s %v", got, err)
	}
	if alias != path {
		if dest, err := os.Readlink(alias); err != nil || dest != path {
			t.Fatal("replaced config symlink", err)
		}
	}
}
