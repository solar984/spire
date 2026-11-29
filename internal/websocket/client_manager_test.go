package websocket

import (
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"golang.org/x/net/websocket"
)

func TestNotificationDisconnectAndReconnect(t *testing.T) {
	manager := NewClientManager()
	server := httptest.NewServer(websocket.Handler(NewController(manager).serveNotifications))
	defer server.Close()
	connect := func() *websocket.Conn {
		t.Helper()
		conn, err := websocket.Dial("ws"+strings.TrimPrefix(server.URL, "http"), "", server.URL)
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { conn.Close() })
		return conn
	}
	waitForClients := func(want int) {
		t.Helper()
		deadline := time.Now().Add(3 * time.Second)
		for time.Now().Before(deadline) {
			manager.mu.Lock()
			count := len(manager.clients)
			manager.mu.Unlock()
			if count == want {
				return
			}
			time.Sleep(time.Millisecond)
		}
		t.Fatalf("expected %d connections", want)
	}
	checkBroadcast := func(event string, clients ...*websocket.Conn) {
		t.Helper()
		manager.Broadcast(event, "test")
		for _, client := range clients {
			client.SetReadDeadline(time.Now().Add(3 * time.Second))
			var msg Message
			if err := websocket.JSON.Receive(client, &msg); err != nil || msg != (Message{event, "test"}) {
				t.Fatalf("received %+v, err %v", msg, err)
			}
		}
	}
	checkBroadcast("notification")
	first, second := connect(), connect()
	waitForClients(2)
	checkBroadcast("notification", first, second)
	first.Close()
	waitForClients(1)
	checkBroadcast("stopTimer", second)
	reconnected := connect()
	waitForClients(2)
	checkBroadcast("notification", second, reconnected)
}

func TestSlowSubscriberDoesNotBlockNotifications(t *testing.T) {
	manager := NewClientManager()
	slow, active := manager.subscribe(), manager.subscribe()
	for i := 0; i < cap(slow)+2; i++ {
		manager.Broadcast("notification", "test")
		<-active
	}
	manager.unsubscribe(slow)
	for range slow {
	}
	manager.unsubscribe(active)
}
