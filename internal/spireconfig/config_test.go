package spireconfig

import (
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"strings"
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

	key := strings.Repeat("a3", 32)
	for _, tc := range []struct {
		name  string
		input map[string]string
		want  Config
	}{
		{
			name:  "default paths",
			input: map[string]string{"encryption_key": key},
			want:  Config{EQEmuConfigPath: filepath.Join(home, "server", "eqemu_config.json"), PreviewAssetsDir: filepath.Join(dir, "preview-assets"), EncryptionKey: key},
		},
		{
			name:  "relative paths",
			input: map[string]string{"eqemu_config_path": "../game/titanium.json", "preview_assets_dir": "media", "encryption_key": key},
			want:  Config{EQEmuConfigPath: filepath.Join(home, "game", "titanium.json"), PreviewAssetsDir: filepath.Join(dir, "media"), EncryptionKey: key},
		},
		{
			name:  "absolute paths",
			input: map[string]string{"eqemu_config_path": filepath.Join(home, "other.json"), "preview_assets_dir": filepath.Join(home, "other-media"), "encryption_key": key},
			want:  Config{EQEmuConfigPath: filepath.Join(home, "other.json"), PreviewAssetsDir: filepath.Join(home, "other-media"), EncryptionKey: key},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			data, err := json.Marshal(tc.input)
			if err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(path, data, 0600); err != nil {
				t.Fatal(err)
			}
			got, err := Load()
			tc.want.Launcher = defaultLauncher()
			tc.want.Quests.HotReload = true
			if err != nil || !reflect.DeepEqual(got, tc.want) {
				t.Fatalf("unexpected instance config or load error: %v", err)
			}
		})
	}

	for _, invalid := range []string{"{", "null", `{"eqemu_config_path":42}`, "{}", `{"encryption_key":""}`, `{"encryption_key":"short"}`, `{"encryption_key":"` + strings.Repeat("xy", 32) + `"}`} {
		if err := os.WriteFile(path, []byte(invalid), 0600); err != nil {
			t.Fatal(err)
		}
		if _, err := Load(); err == nil {
			t.Fatal("accepted invalid config")
		}
	}
}
