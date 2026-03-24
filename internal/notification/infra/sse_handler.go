package infra

import (
	"fmt"
	"log/slog"
	"net/http"
	"strings"
)

// SSEHandler handles Server-Sent Events connections for real-time notifications.
type SSEHandler struct {
	hub *Hub
}

// NewSSEHandler creates a new SSE handler.
func NewSSEHandler(hub *Hub) *SSEHandler {
	return &SSEHandler{hub: hub}
}

// ServeHTTP streams notifications to the client using SSE.
func (h *SSEHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	authHeader := r.Header.Get("Authorization")
	token := strings.TrimPrefix(authHeader, "Bearer ")
	if token == "" || token == authHeader {
		http.Error(w, `{"error":"missing or invalid authorization header"}`, http.StatusUnauthorized)
		return
	}

	userID, err := parseUserIDFromJWT(token)
	if err != nil {
		slog.Warn("sse_handler: invalid token", "error", err)
		http.Error(w, `{"error":"invalid token"}`, http.StatusUnauthorized)
		return
	}

	flusher, ok := w.(http.Flusher)
	if !ok {
		http.Error(w, `{"error":"streaming unsupported"}`, http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")
	w.Header().Set("X-Accel-Buffering", "no")

	conn := NewConnection(userID)
	h.hub.Register(conn)

	slog.Info("sse_handler: client connected", "user_id", userID, "connections", h.hub.ConnectionCount())

	defer func() {
		h.hub.Unregister(conn)
		conn.Close()
		slog.Info("sse_handler: client disconnected", "user_id", userID, "connections", h.hub.ConnectionCount())
	}()

	// Send initial connection event
	fmt.Fprintf(w, "data: {\"type\":\"connected\"}\n\n")
	flusher.Flush()

	ctx := r.Context()
	for {
		select {
		case <-ctx.Done():
			return
		case <-conn.Done():
			return
		case msg, ok := <-conn.Send:
			if !ok {
				return
			}
			fmt.Fprintf(w, "data: %s\n\n", msg)
			flusher.Flush()
		}
	}
}
