package infra

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"time"

	"nhooyr.io/websocket"
)

// WSHandler handles WebSocket connections for real-time notifications.
type WSHandler struct {
	hub *Hub
}

// NewWSHandler creates a new WebSocket handler.
func NewWSHandler(hub *Hub) *WSHandler {
	return &WSHandler{hub: hub}
}

// ServeHTTP upgrades the HTTP connection to a WebSocket and manages the lifecycle.
func (h *WSHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	token := r.URL.Query().Get("token")
	if token == "" {
		http.Error(w, `{"error":"missing token query parameter"}`, http.StatusUnauthorized)
		return
	}

	userID, err := parseUserIDFromJWT(token)
	if err != nil {
		slog.Warn("ws_handler: invalid token", "error", err)
		http.Error(w, `{"error":"invalid token"}`, http.StatusUnauthorized)
		return
	}

	wsConn, err := websocket.Accept(w, r, &websocket.AcceptOptions{
		InsecureSkipVerify: true, // CORS handled by gateway
	})
	if err != nil {
		slog.Error("ws_handler: accept error", "error", err)
		return
	}

	conn := NewConnection(userID)
	h.hub.Register(conn)

	slog.Info("ws_handler: client connected", "user_id", userID, "connections", h.hub.ConnectionCount())

	defer func() {
		h.hub.Unregister(conn)
		conn.Close()
		wsConn.CloseNow()
		slog.Info("ws_handler: client disconnected", "user_id", userID, "connections", h.hub.ConnectionCount())
	}()

	ctx, cancel := context.WithCancel(r.Context())
	defer cancel()

	// Read loop: detect client close/pings
	go func() {
		defer cancel()
		for {
			_, _, err := wsConn.Read(ctx)
			if err != nil {
				return
			}
		}
	}()

	// Write loop: send messages from hub to websocket
	if err := h.writeLoop(ctx, wsConn, conn); err != nil {
		slog.Debug("ws_handler: write loop ended", "error", err, "user_id", userID)
	}
}

func (h *WSHandler) writeLoop(ctx context.Context, wsConn *websocket.Conn, conn *Connection) error {
	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-conn.Done():
			return nil
		case msg, ok := <-conn.Send:
			if !ok {
				return nil
			}

			writeCtx, writeCancel := context.WithTimeout(ctx, 5*time.Second)
			err := wsConn.Write(writeCtx, websocket.MessageText, msg)
			writeCancel()

			if err != nil {
				return fmt.Errorf("ws_handler: write: %w", err)
			}
		}
	}
}
