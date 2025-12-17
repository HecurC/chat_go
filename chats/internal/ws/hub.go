package ws

import (
	"sync"
)

type HubMessage struct {
	ChatID  uint
	Payload []byte
}

type Hub struct {
	clients    map[*Client]bool
	register   chan *Client
	unregister chan *Client
	broadcast  chan HubMessage
	mu         sync.Mutex
}

func NewHub() *Hub {
	return &Hub{
		clients:    make(map[*Client]bool),
		register:   make(chan *Client),
		unregister: make(chan *Client),
		broadcast:  make(chan HubMessage),
	}
}

func (h *Hub) Register(client *Client) {
	h.register <- client
}

func (h *Hub) Unregister(client *Client) {
	h.unregister <- client
}

func (h *Hub) Broadcast(chatID uint, payload []byte) {
	h.broadcast <- HubMessage{
		ChatID:  chatID,
		Payload: payload,
	}
}

func (h *Hub) Run() {
	for {
		select {
		case client := <-h.register:
			h.mu.Lock()
			h.clients[client] = true
			h.mu.Unlock()

		case client := <-h.unregister:
			h.mu.Lock()
			if _, ok := h.clients[client]; ok {
				delete(h.clients, client)
				close(client.Send)
			}
			h.mu.Unlock()

		case msg := <-h.broadcast:
			h.mu.Lock()
			for c := range h.clients {
				if c.ChatID == msg.ChatID {
					select {
					case c.Send <- msg.Payload:
					default:
						close(c.Send)
						delete(h.clients, c)
					}
				}
			}
			h.mu.Unlock()
		}
	}
}
