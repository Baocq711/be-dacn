package v1

import (
	"encoding/json"
	"sync"

	"github.com/Baocq711/be-dacn/shared/pkg/logger"
	"github.com/gorilla/websocket"
)

type Hub struct {
	mu      sync.RWMutex
	clients map[string]map[*websocket.Conn]struct{}
	logger  *logger.Logger
}

func NewHub(l *logger.Logger) *Hub {
	return &Hub{
		clients: make(map[string]map[*websocket.Conn]struct{}),
		logger:  l,
	}
}

func (h *Hub) Add(userId string, conn *websocket.Conn) {
	h.mu.Lock()
	defer h.mu.Unlock()
	conns, ok := h.clients[userId]
	if !ok {
		conns = make(map[*websocket.Conn]struct{})
		h.clients[userId] = conns
	}
	conns[conn] = struct{}{}
}

func (h *Hub) Remove(userId string, conn *websocket.Conn) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if conns, ok := h.clients[userId]; ok {
		delete(conns, conn)
		if len(conns) == 0 {
			delete(h.clients, userId)
		}
	}
}

func (h *Hub) Broadcast(userId string, notification *Notification) {
	h.mu.RLock()
	conns, ok := h.clients[userId]
	if !ok || len(conns) == 0 {
		h.mu.RUnlock()
		return
	}
	targets := make([]*websocket.Conn, 0, len(conns))
	for c := range conns {
		targets = append(targets, c)
	}
	h.mu.RUnlock()

	payload, err := json.Marshal(notification)
	if err != nil {
		if h.logger != nil {
			h.logger.Error("marshal notification for ws", logger.Attr("error", err))
		}
		return
	}
	for _, c := range targets {
		if err := c.WriteMessage(websocket.TextMessage, payload); err != nil {
			if h.logger != nil {
				h.logger.Warn("ws write failed", logger.Attr("error", err))
			}
			_ = c.Close()
			h.Remove(userId, c)
		}
	}
}
