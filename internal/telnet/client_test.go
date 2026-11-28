package telnet

import (
	"bufio"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/Akkadius/spire/internal/eqemuserverconfig"
	"github.com/Akkadius/spire/internal/logger"
	"github.com/Akkadius/spire/internal/pathmgmt"
	"github.com/Akkadius/spire/internal/spireconfig"
)

// Serve a single console session. Each response identifies the world that received the command.
func worldConsole(t *testing.T, name string) (int, <-chan struct{}) {
	t.Helper()
	listener, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { listener.Close() })
	closed := make(chan struct{})
	go func() {
		defer close(closed)
		conn, err := listener.Accept()
		if err != nil {
			return
		}
		defer conn.Close()
		fmt.Fprint(conn, "assuming admin\n\r> ")
		scanner := bufio.NewScanner(conn)
		for scanner.Scan() {
			reply := "OK"
			if scanner.Text() == "status" {
				reply = name
			}
			fmt.Fprint(conn, reply+linebreak)
		}
	}()
	return listener.Addr().(*net.TCPAddr).Port, closed
}

func TestCommandUsesCurrentWorldConfig(t *testing.T) {
	first, firstClosed := worldConsole(t, "first")
	second, secondClosed := worldConsole(t, "second")
	path := filepath.Join(t.TempDir(), "titanium.json")
	log := logger.NewAppLogger()
	paths := pathmgmt.NewPathManagement(spireconfig.Config{EQEmuConfigPath: path})
	client := NewClient(log, eqemuserverconfig.NewConfig(log, paths))
	t.Cleanup(client.Close)
	configure := func(enabled bool, port int) {
		t.Helper()
		config := fmt.Sprintf(`{"server":{"world":{"telnet":{"enabled":%t,"port":%d}}}}`, enabled, port)
		temp := path + ".new"
		if err := os.WriteFile(temp, []byte(config), 0600); err != nil {
			t.Fatal(err)
		}
		// An editor can replace a config while preserving its size and timestamp.
		stamp := time.Unix(1700000000, 0)
		if err := os.Chtimes(temp, stamp, stamp); err != nil {
			t.Fatal(err)
		}
		if err := os.Rename(temp, path); err != nil {
			t.Fatal(err)
		}
	}
	expectWorld := func(want string) {
		t.Helper()
		reply, err := client.Command(CommandConfig{Command: "status"})
		if err != nil || strings.TrimSpace(reply) != want {
			t.Fatalf("wanted %q, got %q, %v", want, reply, err)
		}
	}
	expectClosed := func(closed <-chan struct{}) {
		t.Helper()
		select {
		case <-closed:
		case <-time.After(2 * time.Second):
			t.Fatal("previous console connection remained open")
		}
	}

	configure(true, first)
	expectWorld("first")
	expectWorld("first")
	configure(true, second)
	expectWorld("second")
	expectClosed(firstClosed)
	configure(false, second)
	if _, err := client.Command(CommandConfig{Command: "status"}); err == nil || !strings.Contains(err.Error(), "disabled") {
		t.Fatalf("expected disabled telnet, got %v", err)
	}
	expectClosed(secondClosed)
}
