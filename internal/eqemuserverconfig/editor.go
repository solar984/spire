package eqemuserverconfig

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/Akkadius/spire/internal/configfile"
)

const webhookField = "web-admin.discord.crash_log_webhook"

var (
	errInvalidChange = errors.New("invalid config change")
	errConflict      = errors.New("config changed since it was opened")
)

type Change struct {
	Path   string          `json:"path"`
	Before json.RawMessage `json:"before,omitempty"` // omitted only if the field was absent
	Value  json.RawMessage `json:"value,omitempty"`
	Remove bool            `json:"remove,omitempty"`
}

var editorFields = makeEditorFields()

func makeEditorFields() map[string]bool {
	fields := map[string]bool{webhookField: true}
	add := func(group string, keys string) {
		for _, key := range strings.Fields(keys) {
			fields[group+"."+key] = true
		}
	}
	add("server.world", "longname shortname address localaddress key")
	add("server.world.telnet", "enabled ip port")
	add("server.world.tcp", "ip port")
	add("server.zones", "defaultstatus")
	add("server.zones.ports", "low high")
	add("server.ucs", "host port")
	for _, db := range []string{"database", "content_database", "qsdatabase"} {
		add("server."+db, "host port db username password")
	}
	for i := 1; i <= 5; i++ {
		add("server.world.loginserver"+strconv.Itoa(i), "host port account password legacy")
	}
	return fields
}

func objectDocument(data []byte) error {
	if !json.Valid(data) || bytes.TrimSpace(data)[0] != '{' {
		return errors.New("expected a valid game config JSON object")
	}
	return nil
}

func (e *Config) editableValues(webhookOnly bool) (map[string]json.RawMessage, error) {
	doc, err := os.ReadFile(e.pathmgmt.GetEQEmuServerConfigFilePath())
	if err != nil {
		return nil, err
	}
	if err := objectDocument(doc); err != nil {
		return nil, err
	}
	fields := map[string]json.RawMessage{}
	for path := range editorFields {
		if (path == webhookField) != webhookOnly {
			continue
		}
		raw, err := fieldValue(doc, path)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", path, err)
		}
		if len(raw) > 0 {
			if raw[0] == '{' || raw[0] == '[' {
				return nil, fmt.Errorf("%s: expected a scalar", path)
			}
			fields[path] = raw
		}
	}
	return fields, nil
}

// edit holds the same directory lock across the read, all edits, and publication.
func (e *Config) edit(apply func([]byte) ([]byte, error)) error {
	e.mu.Lock()
	defer e.mu.Unlock()
	path, err := filepath.EvalSymlinks(e.pathmgmt.GetEQEmuServerConfigFilePath())
	if err != nil {
		return err
	}
	lock, err := configfile.LockDir(filepath.Dir(path))
	if err != nil {
		return err
	}
	defer lock.Close()
	info, err := os.Stat(path)
	if err != nil {
		return err
	}
	if !info.Mode().IsRegular() {
		return fmt.Errorf("expected a regular config at %s", path)
	}
	doc, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	if err := objectDocument(doc); err != nil {
		return err
	}
	updated, err := apply(doc)
	if err != nil {
		return err
	}
	if !bytes.Equal(doc, updated) {
		if err := configfile.Replace(path, updated, info, info.Mode().Perm()); err != nil {
			return err
		}
	}
	e.cachedConfig = nil
	return nil
}

func sameValue(a, b json.RawMessage) bool {
	if bytes.Equal(a, b) {
		return true
	}
	if len(a) == 0 || len(b) == 0 || a[0] != '"' || b[0] != '"' {
		return false
	}
	var x, y string
	return json.Unmarshal(a, &x) == nil && json.Unmarshal(b, &y) == nil && x == y
}

func (e *Config) Apply(changes []Change) error {
	seen := map[string]bool{}
	for _, ch := range changes {
		if !editorFields[ch.Path] || seen[ch.Path] || (ch.Remove && ch.Value != nil) || (!ch.Remove && ch.Value == nil) {
			return fmt.Errorf("%w: expected one set or remove per editable field", errInvalidChange)
		}
		seen[ch.Path] = true
		if ch.Before != nil && (!json.Valid(ch.Before) || ch.Before[0] == '[' || ch.Before[0] == '{') {
			return fmt.Errorf("%w: %s requires a scalar original value", errInvalidChange, ch.Path)
		}
		if ch.Value != nil && !json.Valid(ch.Value) {
			return fmt.Errorf("%w: invalid value", errInvalidChange)
		}
		if ch.Value != nil && ch.Value[0] != '"' && string(ch.Value) != "null" {
			return fmt.Errorf("%w: %s expects text or null", errInvalidChange, ch.Path)
		}
		if ch.Path == "server.world.longname" || ch.Path == "server.world.shortname" {
			if ch.Remove || string(ch.Value) == "null" || string(ch.Value) == `""` {
				return fmt.Errorf("%w: %s is required", errInvalidChange, ch.Path)
			}
		}
	}
	return e.edit(func(doc []byte) ([]byte, error) {
		for _, ch := range changes {
			current, err := fieldValue(doc, ch.Path)
			if err != nil {
				return nil, fmt.Errorf("%w: %s (%v)", errConflict, ch.Path, err)
			}
			// A retry after a lost response may already have applied this edit.
			if sameValue(current, ch.Value) {
				continue
			}
			if !sameValue(current, ch.Before) {
				return nil, fmt.Errorf("%w: %s", errConflict, ch.Path)
			}
			doc, err = writeField(doc, ch.Path, ch.Value)
			if err != nil {
				return nil, err
			}
		}
		return doc, nil
	})
}
