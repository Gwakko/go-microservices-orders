package infra

import (
	"sync"

	"github.com/gwakko/go-microservices-orders/pkg/types"
)

// Connection represents a single client connection (WebSocket or SSE).
type Connection struct {
	UserID types.UserID
	Send   chan []byte
	done   chan struct{}
}

// NewConnection creates a connection for the given user.
func NewConnection(userID types.UserID) *Connection {
	return &Connection{
		UserID: userID,
		Send:   make(chan []byte, 64),
		done:   make(chan struct{}),
	}
}

// Done returns a channel that is closed when the connection should terminate.
func (c *Connection) Done() <-chan struct{} {
	return c.done
}

// Close signals the connection to stop.
func (c *Connection) Close() {
	select {
	case <-c.done:
	default:
		close(c.done)
	}
}

// Hub manages user-scoped connections.
type Hub struct {
	mu          sync.RWMutex
	connections map[types.UserID]map[*Connection]bool
}

// NewHub creates a new connection hub.
func NewHub() *Hub {
	return &Hub{
		connections: make(map[types.UserID]map[*Connection]bool),
	}
}

// Register adds a connection to the hub.
func (h *Hub) Register(conn *Connection) {
	h.mu.Lock()
	defer h.mu.Unlock()

	if h.connections[conn.UserID] == nil {
		h.connections[conn.UserID] = make(map[*Connection]bool)
	}
	h.connections[conn.UserID][conn] = true
}

// Unregister removes a connection from the hub and closes its send channel.
func (h *Hub) Unregister(conn *Connection) {
	h.mu.Lock()
	defer h.mu.Unlock()

	userConns, ok := h.connections[conn.UserID]
	if !ok {
		return
	}

	if _, exists := userConns[conn]; exists {
		delete(userConns, conn)
		close(conn.Send)
	}

	if len(userConns) == 0 {
		delete(h.connections, conn.UserID)
	}
}

// SendToUser sends a message to all connections belonging to the given user.
// Slow clients are skipped (non-blocking send).
func (h *Hub) SendToUser(userID types.UserID, msg []byte) {
	h.mu.RLock()
	defer h.mu.RUnlock()

	userConns, ok := h.connections[userID]
	if !ok {
		return
	}

	for conn := range userConns {
		select {
		case conn.Send <- msg:
		default:
			// skip slow client
		}
	}
}

// Broadcast sends a message to all connected clients.
func (h *Hub) Broadcast(msg []byte) {
	h.mu.RLock()
	defer h.mu.RUnlock()

	for _, userConns := range h.connections {
		for conn := range userConns {
			select {
			case conn.Send <- msg:
			default:
			}
		}
	}
}

// ConnectionCount returns the total number of active connections.
func (h *Hub) ConnectionCount() int {
	h.mu.RLock()
	defer h.mu.RUnlock()

	count := 0
	for _, userConns := range h.connections {
		count += len(userConns)
	}
	return count
}

// CloseAll closes all connections in the hub.
func (h *Hub) CloseAll() {
	h.mu.Lock()
	defer h.mu.Unlock()

	for userID, userConns := range h.connections {
		for conn := range userConns {
			conn.Close()
			close(conn.Send)
			delete(userConns, conn)
		}
		delete(h.connections, userID)
	}
}
