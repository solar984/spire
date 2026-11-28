package eqemuserverconfig

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strconv"

	"github.com/Akkadius/spire/internal/configfile"
)

// Titanium compares JsonCpp's string form to the literal "true".
type worldLock bool

func (l *worldLock) UnmarshalJSON(data []byte) error {
	switch data[0] {
	case '"':
		var s string
		if err := json.Unmarshal(data, &s); err != nil {
			return err
		}
		*l = s == "true"
	case '[', '{':
		return fmt.Errorf("server.world.locked must be a scalar")
	default:
		*l = string(data) == "true"
	}
	return nil
}

func (e *Config) SetWorldLocked(locked bool) error {
	_, err := e.editWorldLock(func(bool) bool { return locked })
	return err
}

// ToggleWorldLocked uses the latest saved value when world is offline.
func (e *Config) ToggleWorldLocked() (bool, error) {
	return e.editWorldLock(func(saved bool) bool { return !saved })
}

func (e *Config) editWorldLock(change func(bool) bool) (bool, error) {
	e.mu.Lock()
	defer e.mu.Unlock()
	path, err := filepath.EvalSymlinks(e.pathmgmt.GetEQEmuServerConfigFilePath())
	if err != nil {
		return false, err
	}
	lock, err := configfile.LockDir(filepath.Dir(path))
	if err != nil {
		return false, err
	}
	defer lock.Close()
	info, err := os.Stat(path)
	if err != nil {
		return false, err
	}
	if !info.Mode().IsRegular() {
		return false, fmt.Errorf("expected a regular game config at %s", path)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return false, err
	}
	updated, locked, err := editWorldLockJSON(data, change)
	if err != nil {
		return false, fmt.Errorf("edit %s: %w", path, err)
	}
	if updated != nil {
		if err := configfile.Replace(path, updated, info, info.Mode().Perm()); err != nil {
			return false, err
		}
	}
	e.cachedConfig = nil
	return locked, nil
}

// jsonMemberBounds locates a value within a JSON object using the decoder's byte offsets.
// A missing member has a negative start. Repeated target keys are ambiguous.
func jsonMemberBounds(object []byte, name string) (start, end int, err error) {
	dec := json.NewDecoder(bytes.NewReader(object))
	opening, err := dec.Token()
	if err != nil {
		return 0, 0, err
	}
	if opening != json.Delim('{') {
		return 0, 0, fmt.Errorf("expected an object containing %q", name)
	}
	start = -1
	for dec.More() {
		key, err := dec.Token()
		if err != nil {
			return 0, 0, err
		}
		var value json.RawMessage
		if err := dec.Decode(&value); err != nil {
			return 0, 0, err
		}
		if key == name {
			if start >= 0 {
				return 0, 0, fmt.Errorf("duplicate key %q", name)
			}
			end = int(dec.InputOffset())
			start = end - len(value)
		}
	}
	return start, end, nil
}

func editWorldLockJSON(data []byte, change func(bool) bool) ([]byte, bool, error) {
	if !json.Valid(data) {
		return nil, false, fmt.Errorf("invalid JSON")
	}
	object := data
	offset := 0
	for _, name := range []string{"server", "world"} {
		start, end, err := jsonMemberBounds(object, name)
		if err != nil {
			return nil, false, err
		}
		if start < 0 {
			return nil, false, fmt.Errorf("missing %q object", name)
		}
		offset += start
		object = object[start:end]
	}

	start, end, err := jsonMemberBounds(object, "locked")
	if err != nil {
		return nil, false, err
	}
	var current worldLock
	if start >= 0 {
		if err := json.Unmarshal(object[start:end], &current); err != nil {
			return nil, false, err
		}
	}
	next := change(bool(current))
	if next == bool(current) {
		return nil, next, nil
	}

	value := strconv.FormatBool(next)
	if start < 0 {
		// Insert before the first member, reusing its indentation and line endings.
		rest := bytes.TrimLeft(object[1:], " \t\r\n")
		start = len(object) - len(rest)
		end = start
		value = `"locked": ` + value
		if rest[0] != '}' {
			value += "," + string(object[1:start])
		}
	} else if object[start] == '"' {
		value = strconv.Quote(value)
	}
	updated := make([]byte, 0, len(data)+len(value)-(end-start))
	updated = append(updated, data[:offset+start]...)
	updated = append(updated, value...)
	updated = append(updated, data[offset+end:]...)
	return updated, next, nil
}
