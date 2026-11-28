package eqemuserverconfig

import (
	"encoding/json"
	"fmt"
	"strconv"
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
	var next bool
	err := e.edit(func(doc []byte) ([]byte, error) {
		// A lock command must target an existing world configuration.
		world, err := fieldValue(doc, "server.world")
		if err != nil {
			return nil, err
		}
		if len(world) == 0 || world[0] != '{' {
			return nil, fmt.Errorf("missing world object")
		}
		const path = "server.world.locked"
		value, err := fieldValue(doc, path)
		if err != nil {
			return nil, err
		}
		var current worldLock
		if value != nil {
			if err := json.Unmarshal(value, &current); err != nil {
				return nil, err
			}
		}
		next = change(bool(current))
		if next == bool(current) {
			return doc, nil
		}
		replacement := strconv.FormatBool(next)
		if len(value) > 0 && value[0] == '"' {
			replacement = strconv.Quote(replacement)
		}
		return writeField(doc, path, json.RawMessage(replacement))
	})
	return next, err
}
