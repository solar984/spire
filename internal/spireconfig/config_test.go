package spireconfig

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

func TestLoad(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	dir := filepath.Join(home, "spire")
	if err := os.Mkdir(dir, 0700); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(dir, "spire_config.json")
	if _, err := Load(); !os.IsNotExist(err) {
		t.Fatalf("missing instance config: got %v", err)
	}

	for _, tc := range []struct {
		name string
		data string
		want Config
	}{
		{"defaults", "{}", Config{filepath.Join(home, "server", "eqemu_config.json"), filepath.Join(dir, "preview-assets")}},
		{"relative paths", `{"eqemu_config_path":"../game/titanium.json","preview_assets_dir":"media"}`, Config{filepath.Join(home, "game", "titanium.json"), filepath.Join(dir, "media")}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if err := os.WriteFile(path, []byte(tc.data), 0600); err != nil {
				t.Fatal(err)
			}
			got, err := Load()
			if err != nil || got != tc.want {
				t.Fatalf("Load() = %+v, %v; want %+v", got, err, tc.want)
			}
		})
	}

	absolute := Config{filepath.Join(home, "other.json"), filepath.Join(home, "other-media")}
	data, err := json.Marshal(absolute)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, data, 0600); err != nil {
		t.Fatal(err)
	}
	if got, err := Load(); err != nil || got != absolute {
		t.Fatalf("absolute paths: got %+v, %v; want %+v", got, err, absolute)
	}

	for _, invalid := range []string{"{", "null", `{"eqemu_config_path":42}`} {
		if err := os.WriteFile(path, []byte(invalid), 0600); err != nil {
			t.Fatal(err)
		}
		if _, err := Load(); err == nil {
			t.Fatalf("accepted invalid config %q", invalid)
		}
	}
}
