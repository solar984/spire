package eqemuserverconfig

import (
	"bytes"
	"encoding/json"
	"fmt"
	"strings"
)

// Offsets from encoding/json let us edit a member without reformatting its siblings.
type memberBounds struct{ start, end, deleteStart, deleteEnd int }

func findMember(object []byte, name string) (memberBounds, error) {
	d := json.NewDecoder(bytes.NewReader(object))
	token, err := d.Token()
	if err != nil {
		return memberBounds{}, err
	}
	if token != json.Delim('{') {
		return memberBounds{}, fmt.Errorf("expected an object containing %q", name)
	}
	var found memberBounds
	first := true
	for d.More() {
		prev := int(d.InputOffset())
		key, err := d.Token()
		if err != nil {
			return found, err
		}
		var value json.RawMessage
		if err := d.Decode(&value); err != nil {
			return found, err
		}
		if key == name {
			if found.end != 0 {
				return found, fmt.Errorf("duplicate key %q", name)
			}
			end := int(d.InputOffset())
			found = memberBounds{start: end - len(value), end: end, deleteStart: prev, deleteEnd: end}
			if first {
				// When the first member is removed, consume its following comma.
				found.deleteStart = len(object) - len(bytes.TrimLeft(object[prev:], " \n\t\r"))
				if d.More() {
					found.deleteEnd = len(object) - len(bytes.TrimLeft(object[end:], ", \n\t\r"))
				}
			} else {
				// More() may already have skipped whitespace immediately before the comma.
				found.deleteStart = len(bytes.TrimRight(object[:prev], " \n\t\r"))
			}
		}
		first = false
	}
	return found, nil
}

func fieldValue(data []byte, path string) (json.RawMessage, error) {
	for _, name := range strings.Split(path, ".") {
		if bytes.Equal(data, []byte("null")) {
			return nil, nil
		}
		field, err := findMember(data, name)
		if err != nil {
			return nil, err
		}
		if field.end == 0 {
			return nil, nil
		}
		data = data[field.start:field.end]
	}
	return data, nil
}

func splice(data []byte, start, end int, value []byte) []byte {
	out := make([]byte, 0, len(data)+len(value)-(end-start))
	out = append(out, data[:start]...)
	out = append(out, value...)
	return append(out, data[end:]...)
}

// writeField inserts, changes, or removes a leaf. A nil value means deletion.
// Missing parents are built only when a value is explicitly set.
func writeField(object []byte, path string, value json.RawMessage) ([]byte, error) {
	key, rest, nested := strings.Cut(path, ".")
	field, err := findMember(object, key)
	if err != nil {
		return nil, err
	}
	if field.end == 0 && value == nil {
		return object, nil
	}

	if nested {
		child := []byte("{}")
		if field.end != 0 {
			child = object[field.start:field.end]
			if bytes.Equal(child, []byte("null")) {
				if value == nil {
					return object, nil
				}
				child = []byte("{}")
			}
		}
		updated, err := writeField(child, rest, value)
		if err != nil {
			return nil, err
		}
		if value == nil && emptyObject(updated) && optionalSection(key) {
			value = nil
		} else {
			value = updated
		}
	}
	if value == nil {
		return splice(object, field.deleteStart, field.deleteEnd, nil), nil
	}
	if field.end != 0 {
		return splice(object, field.start, field.end, value), nil
	}

	// Copy the first member's indentation, including CRLF on Windows.
	opening := bytes.IndexByte(object, '{') + 1
	start := len(object) - len(bytes.TrimLeft(object[opening:], " \t\r\n"))
	member, _ := json.Marshal(key)
	member = append(member, ':', ' ')
	member = append(member, value...)
	if object[start] != '}' {
		member = append(member, ',')
		member = append(member, object[opening:start]...)
	}
	return splice(object, start, start, member), nil
}

func emptyObject(data []byte) bool {
	body := bytes.TrimSpace(data)
	return len(body) >= 2 && body[0] == '{' && len(bytes.TrimSpace(body[1:len(body)-1])) == 0
}

func optionalSection(name string) bool {
	switch name {
	case "content_database", "qsdatabase", "loginserver1", "loginserver2", "loginserver3", "loginserver4", "loginserver5":
		return true
	}
	return false
}
