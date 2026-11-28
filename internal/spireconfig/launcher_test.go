package spireconfig

import (
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func TestSetLauncherStart(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	dir := filepath.Join(home, "spire")
	if err := os.Mkdir(dir, 0700); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(dir, "spire_config.json")
	// Older instance configs omit the flag. Include a number that float64 cannot represent.
	input := `{"encryption_key":"` + strings.Repeat("ab", 32) + `","eqemu_config_path":"../custom/game.json","unknown":9007199254740993}`
	if err := os.WriteFile(path, []byte(input), 0600); err != nil {
		t.Fatal(err)
	}
	if err := SetLauncherStart(false); err != nil {
		t.Fatal(err)
	}
	if data, err := os.ReadFile(path); err != nil || string(data) != input {
		t.Fatal("a repeated Stop rewrote the config")
	}
	var want map[string]json.RawMessage
	if err := json.Unmarshal([]byte(input), &want); err != nil {
		t.Fatal(err)
	}
	for _, start := range []bool{true, false} {
		if err := SetLauncherStart(start); err != nil {
			t.Fatal(err)
		}
		cfg, err := Load()
		if err != nil || cfg.LauncherStart != start {
			t.Fatalf("expected launcher_start=%t on a fresh load: %v", start, err)
		}
		data, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		var got map[string]json.RawMessage
		if err := json.Unmarshal(data, &got); err != nil {
			t.Fatal(err)
		}
		delete(got, "launcher_start")
		if !reflect.DeepEqual(got, want) {
			t.Fatal("a launcher transition changed another setting")
		}
		if start {
			// An operator saves an additional setting before Stop.
			want["later"] = json.RawMessage(`"kept"`)
			got["later"] = want["later"]
			got["launcher_start"] = json.RawMessage("true")
			edited, err := json.Marshal(got)
			if err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(path, edited, 0600); err != nil {
				t.Fatal(err)
			}
		}
	}
	invalid := `{"launcher_start":false,"encryption_key":"incomplete"}`
	if err := os.WriteFile(path, []byte(invalid), 0600); err != nil {
		t.Fatal(err)
	}
	if err := SetLauncherStart(true); err == nil {
		t.Fatal("accepted an invalid instance config")
	}
	if data, err := os.ReadFile(path); err != nil || string(data) != invalid {
		t.Fatal("a failed Start rewrote the config")
	}
}
