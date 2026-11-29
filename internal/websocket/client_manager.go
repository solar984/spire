package websocket

import (
	"encoding/json"
	"sync"
)

type ClientManager struct {
	mu      sync.Mutex
	clients map[chan string]struct{}
}

func NewClientManager() *ClientManager {
	return &ClientManager{clients: make(map[chan string]struct{})}
}

func (m *ClientManager) subscribe() chan string {
	m.mu.Lock()
	defer m.mu.Unlock()
	messages := make(chan string, 16)
	m.clients[messages] = struct{}{}
	return messages
}

func (m *ClientManager) unsubscribe(messages chan string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if _, ok := m.clients[messages]; ok {
		delete(m.clients, messages)
		close(messages)
	}
}

type Message struct {
	Type    string `json:"type"`
	Message string `json:"message"`
}

func (m *ClientManager) Broadcast(msgType string, message string) {
	// Both fields are strings and can always be encoded as JSON.
	data, _ := json.Marshal(Message{Type: msgType, Message: message})
	text := string(data)
	m.mu.Lock()
	defer m.mu.Unlock()
	for messages := range m.clients {
		select {
		case messages <- text:
		default:
			// Disconnect a stalled browser so it cannot hold up the launcher.
			delete(m.clients, messages)
			close(messages)
		}
	}
}
