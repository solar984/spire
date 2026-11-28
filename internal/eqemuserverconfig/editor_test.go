package eqemuserverconfig

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/labstack/echo/v4"
)

func TestEditorRoutesPreserveHandEdits(t *testing.T) {
	path := filepath.Join(t.TempDir(), "titanium.json")
	original := `{
  "future": 9007199254740993,
  "server": {
    "zones": {"ports": {"low":"10000","high":"10499"}},
    "world": {"longname":"Old", "shortname":"dev", "loginserver3":{"host":"third","extra":7}},
    "database":{"password":"sample-credential"}
  }
}
`
	write := func(data string) {
		t.Helper()
		if err := os.WriteFile(path, []byte(data), 0600); err != nil {
			t.Fatal(err)
		}
	}
	check := func(want string) {
		t.Helper()
		got, err := os.ReadFile(path)
		if err != nil || string(got) != want {
			t.Fatalf("edited file:\n%s\nwant:\n%s (%v)", got, want, err)
		}
	}
	write(original)
	c := NewController(gameConfigAt(path))
	e := echo.New()
	e.GET("/fields", c.fields)
	e.POST("/config", c.save)
	call := func(method, url, body string, status int) string {
		t.Helper()
		req := httptest.NewRequest(method, url, strings.NewReader(body))
		req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
		rec := httptest.NewRecorder()
		e.ServeHTTP(rec, req)
		if rec.Code != status {
			t.Fatalf("%s %s: got %d, want %d: %s", method, url, rec.Code, status, rec.Body)
		}
		return rec.Body.String()
	}
	fields := call(http.MethodGet, "/fields", "", 200)
	if strings.Contains(fields, "future") || !strings.Contains(fields, "server.world.loginserver3.host") || strings.Contains(fields, "loginserver1") {
		t.Fatal("unexpected field snapshot", fields)
	}
	if strings.TrimSpace(call(http.MethodGet, "/fields?section=discord", "", 200)) != "{}" {
		t.Fatal("webhook form received unrelated fields")
	}

	handEdit := strings.Replace(original, "10499", "10999", 1)
	write(handEdit)
	rename := `{"changes":[{"path":"server.world.longname","before":"Old","value":"New"}]}`
	call("POST", "/config", rename, 204)
	saved := strings.Replace(handEdit, `"Old"`, `"New"`, 1)
	check(saved)
	call("POST", "/config", rename, 204) // retry after a lost response
	call("POST", "/config", `{"changes":[{"path":"server.world.shortname","before":"dev","value":"other"},{"path":"server.zones.ports.high","before":"10499","value":"10599"}]}`, 409)
	check(saved)
	errBody := call("POST", "/config", `{"changes":[{"path":"server.database.password","before":"stale","value":"new-secret"}]}`, 409)
	if strings.Contains(errBody, "sample-credential") || strings.Contains(errBody, "new-secret") {
		t.Fatal("conflict returned a secret")
	}
	for _, invalid := range []string{original, `{"changes":[{"path":"server.world","value":"replace"}]}`, `{"changes":[{"path":"server.world.longname","value":""}]}`, `{"changes":[{"path":"server.world.key","vaule":"typo"}]}`, `{"changes":[{"path":"server.world.key","value":[]}]}`, `{"changes":[{"path":"server.world.key","before":{},"remove":true}]}`} {
		call("POST", "/config", invalid, 400)
	}
	check(saved)
	hook := `{"changes":[{"path":"web-admin.discord.crash_log_webhook","value":"test-hook"}]}`
	call("POST", "/config", hook, 204)
	if raw := call("GET", "/fields?section=discord", "", 200); !strings.Contains(raw, "test-hook") || strings.Contains(raw, "password") {
		t.Fatal("bad webhook projection")
	}
	check(strings.Replace(saved, "{\n  ", "{\n  \"web-admin\": {\"discord\": {\"crash_log_webhook\": \"test-hook\"}},\n  ", 1))
	write("invalid JSON")
	call("POST", "/config", hook, 500)
	check("invalid JSON")
}

func TestFieldRemovalAndInsertion(t *testing.T) {
	for _, tc := range []struct{ in, path, value, want string }{
		{`{"a":1, "b":2, "c":3}`, "a", "", `{"b":2, "c":3}`},
		{`{"a":1, "b":2, "c":3}`, "b", "", `{"a":1, "c":3}`},
		{`{"a":1, "b":2, "c":3}`, "c", "", `{"a":1, "b":2}`},
		{`{"a":1}`, "a", "", `{}`},
		{"{\r\n  \"a\":1 ,\r\n  \"b\":2\r\n}", "a", "", "{\r\n  \"b\":2\r\n}"},
		{`{"world":{"loginserver1":{"host":"gone"},"loginserver3":{"host":"third"}}}`, "world.loginserver1.host", "", `{"world":{"loginserver3":{"host":"third"}}}`},
		{`{"world":{"loginserver1":{"host":"gone","custom":42}}}`, "world.loginserver1.host", "", `{"world":{"loginserver1":{"custom":42}}}`},
		{`{"server": {"content_database":null}}`, "server.content_database.host", `"db"`, `{"server": {"content_database":{"host": "db"}}}`},
		{`{"w":{"ho\u0073t":"a","z":1}}`, "w.host", `"b"`, `{"w":{"ho\u0073t":"b","z":1}}`},
	} {
		var value json.RawMessage
		if tc.value != "" {
			value = json.RawMessage(tc.value)
		}
		got, err := writeField([]byte(tc.in), tc.path, value)
		if err != nil || string(got) != tc.want || !json.Valid(got) {
			t.Errorf("edit %s in %s: got %s, want %s (%v)", tc.path, tc.in, got, tc.want, err)
		}
	}
}

func TestEditorDistinguishesNullAndMissing(t *testing.T) {
	path := filepath.Join(t.TempDir(), "game.json")
	if err := os.WriteFile(path, []byte(`{"server":{"world":{"address":null}}}`), 0600); err != nil {
		t.Fatal(err)
	}
	cfg := gameConfigAt(path)
	change := Change{Path: "server.world.address", Value: json.RawMessage(`"addr"`)}
	if err := cfg.Apply([]Change{change}); !errors.Is(err, errConflict) {
		t.Fatal("expected conflict on null", err)
	}
	change.Before = json.RawMessage("null")
	if err := cfg.Apply([]Change{change}); err != nil {
		t.Fatal(err)
	}
	change.Before, change.Value = change.Value, json.RawMessage("null")
	if err := cfg.Apply([]Change{change}); err != nil {
		t.Fatal(err)
	}
	change.Before, change.Value, change.Remove = change.Value, nil, true
	if err := cfg.Apply([]Change{change}); err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile(path)
	if err != nil || string(got) != `{"server":{"world":{}}}` {
		t.Fatal(string(got), err)
	}
}

func TestIndependentEditorsSerializeBatches(t *testing.T) {
	path := filepath.Join(t.TempDir(), "game.json")
	if err := os.WriteFile(path, []byte(`{"server":{"world":{"shortname":"old","longname":"Old"}}}`), 0600); err != nil {
		t.Fatal(err)
	}
	changes := []Change{
		{Path: "server.world.longname", Before: json.RawMessage(`"Old"`), Value: json.RawMessage(`"One"`)},
		{Path: "server.world.longname", Before: json.RawMessage(`"Old"`), Value: json.RawMessage(`"Two"`)},
		{Path: "server.world.shortname", Before: json.RawMessage(`"old"`), Value: json.RawMessage(`"new"`)},
	}
	start := make(chan struct{})
	results := make(chan error, len(changes))
	for _, change := range changes {
		go func() { <-start; results <- gameConfigAt(path).Apply([]Change{change}) }()
	}
	close(start)
	conflicts := 0
	for range changes {
		err := <-results
		if errors.Is(err, errConflict) {
			conflicts++
		} else if err != nil {
			t.Fatal(err)
		}
	}
	cfg, err := gameConfigAt(path).Get()
	if err != nil || conflicts != 1 || cfg.Server.World.Shortname != "new" || (cfg.Server.World.Longname != "One" && cfg.Server.World.Longname != "Two") {
		t.Fatalf("lost or conflicting edits: %d conflicts, %v", conflicts, err)
	}
}
