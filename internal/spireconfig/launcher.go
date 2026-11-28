package spireconfig

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
)

// SetLauncherStart records the operator's choice in the latest instance config.
func SetLauncherStart(start bool) error {
	return updateConfig(func(cfg Config, fields map[string]json.RawMessage) (bool, error) {
		if cfg.LauncherStart == start {
			return false, nil
		}
		fields["launcher_start"] = json.RawMessage(strconv.FormatBool(start))
		return true, nil
	})
}

var ErrInvalidOption = errors.New("invalid launcher option")

// SetLauncherOptions merges the submitted fields with the latest on-disk section.
func SetLauncherOptions(patch map[string]json.RawMessage) error {
	// Validate the submitted types and ranges separately from disk or permission errors.
	options := defaultLauncher()
	data, err := json.Marshal(patch)
	if err != nil {
		return err
	}
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&options); err != nil {
		return fmt.Errorf("%w: %v", ErrInvalidOption, err)
	}
	for name, value := range patch {
		if string(value) == "null" {
			return fmt.Errorf("%w: %s cannot be null", ErrInvalidOption, name)
		}
	}
	if err := options.validate(); err != nil {
		return fmt.Errorf("%w: %v", ErrInvalidOption, err)
	}
	if _, ok := patch["static_zones"]; ok {
		patch["static_zones"], err = json.Marshal(zoneNames(options.StaticZones))
		if err != nil {
			return err
		}
	}
	return updateSection("launcher", patch)
}

func SetQuestHotReload(enabled bool) error {
	return updateSection("quests", map[string]json.RawMessage{"hot_reload": json.RawMessage(strconv.FormatBool(enabled))})
}

func updateSection(name string, patch map[string]json.RawMessage) error {
	return updateConfig(func(_ Config, fields map[string]json.RawMessage) (bool, error) {
		section := make(map[string]json.RawMessage)
		if raw := fields[name]; raw != nil && string(raw) != "null" {
			if err := json.Unmarshal(raw, &section); err != nil {
				return false, err
			}
		}
		changed := false
		for key, value := range patch {
			if !bytes.Equal(section[key], value) {
				section[key] = value
				changed = true
			}
		}
		if !changed {
			return false, nil
		}
		data, err := json.Marshal(section)
		fields[name] = data
		return true, err
	})
}

func updateConfig(edit func(Config, map[string]json.RawMessage) (bool, error)) error {
	path, err := configPath()
	if err != nil {
		return err
	}
	dir := filepath.Dir(path)
	lock, err := lockConfigDir(dir)
	if err != nil {
		return err
	}
	defer lock.Close()

	info, err := os.Lstat(path)
	if err != nil {
		return err
	}
	if !info.Mode().IsRegular() {
		return fmt.Errorf("expected a regular config file at %s", path)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	cfg, err := decodeConfig(path, data)
	if err != nil {
		return err
	}

	// Preserve unknown settings, numeric precision, and the original path strings.
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(data, &fields); err != nil {
		return err
	}
	changed, err := edit(cfg, fields)
	if err != nil || !changed {
		return err
	}
	data, err = json.MarshalIndent(fields, "", "  ")
	if err != nil {
		return err
	}
	tmp, err := os.CreateTemp(dir, ".spire_config.*")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	if _, err = tmp.Write(append(data, '\n')); err == nil {
		err = tmp.Sync()
	}
	closeErr := tmp.Close()
	if err != nil {
		return err
	}
	if closeErr != nil {
		return closeErr
	}
	return os.Rename(tmp.Name(), path)
}
