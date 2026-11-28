package spireconfig

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
)

// SetLauncherStart records the operator's choice in the latest instance config.
func SetLauncherStart(start bool) error {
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
	if cfg.LauncherStart == start {
		return nil
	}

	// Preserve unknown settings, numeric precision, and the original path strings.
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(data, &fields); err != nil {
		return err
	}
	fields["launcher_start"] = json.RawMessage(strconv.FormatBool(start))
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
