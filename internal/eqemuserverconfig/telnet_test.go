package eqemuserverconfig

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestWorldTelnetAddress(t *testing.T) {
	for _, test := range []struct {
		name, settings, address, errText string
	}{
		{"missing", "{}", "", "disabled"},
		{"disabled", `{"telnet":{"enabled":"false","port":"9000"}}`, "", "disabled"},
		{"uppercase", `{"telnet":{"enabled":"TRUE"}}`, "", "disabled"},
		{"Titanium default", `{"telnet":{"enabled":true}}`, "127.0.0.1:9001", ""},
		{"stack default", `{"telnet":{"enabled":"true","ip":"127.0.0.1","port":"9000"}}`, "127.0.0.1:9000", ""},
		{"wildcard", `{"address":"192.0.2.1","tcp":{"port":"4000"},"telnet":{"enabled":true,"ip":"0.0.0.0","port":14000}}`, "127.0.0.1:14000", ""},
		{"loopback bind", `{"telnet":{"enabled":true,"ip":"127.0.0.2","port":14000}}`, "127.0.0.2:14000", ""},
		{"other interface", `{"telnet":{"enabled":true,"ip":"192.0.2.1"}}`, "", "loopback"},
		{"hostname", `{"telnet":{"enabled":true,"ip":"world.example"}}`, "", "loopback"},
		{"zero", `{"telnet":{"enabled":true,"port":"0"}}`, "", "telnet.port"},
		{"out of range", `{"telnet":{"enabled":true,"port":65536}}`, "", "telnet.port"},
		{"empty", `{"telnet":{"enabled":true,"port":""}}`, "", "telnet.port"},
		{"null port", `{"telnet":{"enabled":true,"port":null}}`, "", "telnet.port"},
	} {
		t.Run(test.name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "game.json")
			data := `{"server":{"world":` + test.settings + `}}`
			if err := os.WriteFile(path, []byte(data), 0600); err != nil {
				t.Fatal(err)
			}
			addr, err := gameConfigAt(path).WorldTelnetAddress()
			if addr != test.address || (err == nil) != (test.errText == "") ||
				(err != nil && !strings.Contains(err.Error(), test.errText)) {
				t.Fatalf("got %q, %v", addr, err)
			}
		})
	}
}
