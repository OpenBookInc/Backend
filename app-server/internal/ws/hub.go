package ws

import (
	"log"
	"sync"

	"github.com/openbook/shared/utils"
)

type subscription struct {
	client    *Client
	channel   Channel
	subscribe bool // true = subscribe, false = unsubscribe
}

type Hub struct {
	clients    map[utils.UUID]*Client
	channels   map[Channel]map[*Client]bool // channel name → set of subscribed clients
	register   chan *Client
	unregister chan *Client
	subscribe  chan subscription
	mu         sync.RWMutex
}

func NewHub() *Hub {
	return &Hub{
		clients:    make(map[utils.UUID]*Client),
		channels:   make(map[Channel]map[*Client]bool),
		register:   make(chan *Client),
		unregister: make(chan *Client),
		subscribe:  make(chan subscription),
	}
}

func (h *Hub) Run() {
	for {
		select {
		case client := <-h.register:
			h.mu.Lock()
			// Close existing connection for the same user if any.
			if existing, ok := h.clients[client.userID]; ok {
				h.removeClientFromChannels(existing)
				close(existing.send)
				existing.conn.Close()
			}
			h.clients[client.userID] = client
			h.mu.Unlock()
			log.Printf("ws: client connected (userID=%s, total=%d)", client.userID, len(h.clients))

		case client := <-h.unregister:
			h.mu.Lock()
			if existing, ok := h.clients[client.userID]; ok && existing == client {
				h.removeClientFromChannels(client)
				delete(h.clients, client.userID)
				close(client.send)
			}
			h.mu.Unlock()
			log.Printf("ws: client disconnected (userID=%s, total=%d)", client.userID, len(h.clients))

		case sub := <-h.subscribe:
			h.mu.Lock()
			if sub.subscribe {
				if h.channels[sub.channel] == nil {
					h.channels[sub.channel] = make(map[*Client]bool)
				}
				h.channels[sub.channel][sub.client] = true
				log.Printf("ws: user %s subscribed to %s", sub.client.userID, sub.channel)
			} else {
				delete(h.channels[sub.channel], sub.client)
				log.Printf("ws: user %s unsubscribed from %s", sub.client.userID, sub.channel)
			}
			h.mu.Unlock()
		}
	}
}

// removeClientFromChannels removes a client from all channel subscription sets.
// Must be called with h.mu held.
func (h *Hub) removeClientFromChannels(client *Client) {
	for _, subs := range h.channels {
		delete(subs, client)
	}
}

// SendToChannel sends a pre-serialized message to all subscribers of a channel.
func (h *Hub) SendToChannel(channel Channel, msg []byte) {
	h.mu.RLock()
	defer h.mu.RUnlock()

	for client := range h.channels[channel] {
		select {
		case client.send <- msg:
		default:
			log.Printf("ws: dropping %s message for user %s (buffer full)", channel, client.userID)
		}
	}
}

// SendToUserChannel sends a message to a specific user, but only if they are
// subscribed to the given channel.
func (h *Hub) SendToUserChannel(userID utils.UUID, channel Channel, msg []byte) {
	h.mu.RLock()
	client, ok := h.clients[userID]
	if !ok {
		h.mu.RUnlock()
		return
	}
	_, subscribed := h.channels[channel][client]
	h.mu.RUnlock()

	if !subscribed {
		return
	}

	select {
	case client.send <- msg:
	default:
		log.Printf("ws: dropping %s message for user %s (buffer full)", channel, userID)
	}
}
