package eqemuserverconfig

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/netip"
	"strconv"
)

// WorldTelnetAddress resolves Titanium's IPv4 console in this instance.
func (e *Config) WorldTelnetAddress() (string, error) {
	cfg, err := e.Get()
	if err != nil {
		return "", fmt.Errorf("read world telnet configuration: %w", err)
	}
	settings := cfg.Server.World.Telnet
	if telnetScalar(settings.Enabled) != "true" {
		return "", errors.New("world telnet is disabled in the game configuration")
	}

	host := netip.MustParseAddr("127.0.0.1")
	if settings.IP != "" && settings.IP != "0.0.0.0" {
		host, err = netip.ParseAddr(settings.IP)
		if err != nil || !host.Is4() || !host.IsLoopback() {
			return "", fmt.Errorf("Spire requires an IPv4 loopback or wildcard world telnet bind, got %q", settings.IP)
		}
	}

	port := uint64(9001) // Titanium's default when only enabled is specified.
	if settings.Port != nil {
		port, err = strconv.ParseUint(telnetScalar(settings.Port), 10, 16)
		if err != nil || port == 0 {
			return "", errors.New("server.world.telnet.port must be an integer from 1 to 65535")
		}
	}
	return netip.AddrPortFrom(host, uint16(port)).String(), nil
}

// Titanium compares JsonCpp's string form, accepting quoted and native scalars.
func telnetScalar(raw json.RawMessage) string {
	if len(raw) > 0 && raw[0] == '"' {
		var value string
		_ = json.Unmarshal(raw, &value) // The config reader has validated the JSON.
		return value
	}
	return string(raw)
}
