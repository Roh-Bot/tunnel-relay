package hub

import (
	"log"
	"sync"

	"github.com/Roh-Bot/tunnel-relay/pkg/appcontext"
)

type Hub struct {
	appCtx *appcontext.ApplicationContext

	clients    map[string]*Client
	register   chan *Client
	unregister chan *Client

	mu sync.RWMutex
}

func NewHub(appCtx *appcontext.ApplicationContext) *Hub {
	return &Hub{
		clients:    make(map[string]*Client),
		register:   make(chan *Client),
		unregister: make(chan *Client),
		appCtx:     appCtx,
	}
}

func (h *Hub) Run() {
	defer func() {
		log.Println("Closed Hub Runner")
	}()
	for {
		select {
		case client := <-h.register:
			log.Printf("[HUB] registering client=%s", client.id)

			h.mu.Lock()

			if existing, ok := h.clients[client.id]; ok {
				log.Printf("[HUB] duplicate client detected: %s, closing old connection", client.id)
				existing.close()
			}
			h.clients[client.id] = client

			h.mu.Unlock()

		case client := <-h.unregister:
			log.Printf("[HUB] unregistering client=%s", client.id)
			h.mu.Lock()
			if existing, ok := h.clients[client.id]; ok && existing == client {
				delete(h.clients, client.id)
				client.close()
			}
			h.mu.Unlock()

		case <-h.appCtx.Context().Done():
			h.shutdown()
			return
		}
	}
}

func (h *Hub) Register(c *Client) {
	select {
	case h.register <- c:
	case <-h.appCtx.Context().Done():
	}
}

func (h *Hub) Unregister(c *Client) {
	select {
	case h.unregister <- c:
	case <-h.appCtx.Context().Done():
		// Hub is shutting down, ignore
	}
}

func (h *Hub) GetClients() []string {
	h.mu.RLock()
	defer h.mu.RUnlock()

	ids := make([]string, 0, len(h.clients))
	for id := range h.clients {
		ids = append(ids, id)
	}
	return ids
}

func (h *Hub) SendToClient(target string, message []byte) bool {
	h.mu.RLock()
	client, ok := h.clients[target]
	h.mu.RUnlock()

	if !ok {
		return false
	}

	select {
	case client.send <- message:
		return true
	default:
		return false
	}
}

func (h *Hub) Broadcast(message []byte) {
	h.mu.RLock()
	defer h.mu.RUnlock()

	for _, client := range h.clients {
		select {
		case client.send <- message:
		default:
		}
	}
}

func (h *Hub) shutdown() {
	log.Println("[HUB] shutting down all clients")

	h.mu.Lock()
	defer h.mu.Unlock()

	for _, client := range h.clients {
		client.close()
	}
}
