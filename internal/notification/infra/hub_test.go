package infra

import (
	"testing"

	"github.com/gwakko/go-microservices-orders/pkg/types"
)

func TestHub_RegisterAndSendToUser(t *testing.T) {
	hub := NewHub()
	conn := NewConnection("usr_1")
	hub.Register(conn)

	hub.SendToUser("usr_1", []byte("hello"))

	select {
	case msg := <-conn.Send:
		if string(msg) != "hello" {
			t.Fatalf("expected 'hello', got %q", string(msg))
		}
	default:
		t.Fatal("expected message on Send channel")
	}
}

func TestHub_UnregisterStopsDelivery(t *testing.T) {
	hub := NewHub()
	conn := NewConnection("usr_1")
	hub.Register(conn)
	hub.Unregister(conn)

	hub.SendToUser("usr_1", []byte("should not arrive"))

	select {
	case msg, ok := <-conn.Send:
		if ok {
			t.Fatalf("unexpected message after unregister: %q", string(msg))
		}
		// channel closed is expected
	default:
		// no message is also acceptable since channel was closed
	}
}

func TestHub_SendToUserOnlySendsToCorrectUser(t *testing.T) {
	hub := NewHub()
	conn1 := NewConnection("usr_1")
	conn2 := NewConnection("usr_2")
	hub.Register(conn1)
	hub.Register(conn2)

	hub.SendToUser("usr_1", []byte("for user 1"))

	select {
	case msg := <-conn1.Send:
		if string(msg) != "for user 1" {
			t.Fatalf("expected 'for user 1', got %q", string(msg))
		}
	default:
		t.Fatal("expected message for usr_1")
	}

	select {
	case msg := <-conn2.Send:
		t.Fatalf("usr_2 should not have received message, got %q", string(msg))
	default:
		// correct: no message for usr_2
	}
}

func TestHub_Broadcast(t *testing.T) {
	hub := NewHub()
	conn1 := NewConnection("usr_1")
	conn2 := NewConnection("usr_2")
	hub.Register(conn1)
	hub.Register(conn2)

	hub.Broadcast([]byte("broadcast"))

	for _, conn := range []*Connection{conn1, conn2} {
		select {
		case msg := <-conn.Send:
			if string(msg) != "broadcast" {
				t.Fatalf("expected 'broadcast', got %q", string(msg))
			}
		default:
			t.Fatalf("expected broadcast message for user %s", conn.UserID)
		}
	}
}

func TestHub_ConnectionCount(t *testing.T) {
	tests := []struct {
		name    string
		users   []types.UserID
		want    int
	}{
		{"empty", nil, 0},
		{"one", []types.UserID{"usr_1"}, 1},
		{"multiple_users", []types.UserID{"usr_1", "usr_2", "usr_3"}, 3},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			hub := NewHub()
			for _, uid := range tt.users {
				hub.Register(NewConnection(uid))
			}
			if got := hub.ConnectionCount(); got != tt.want {
				t.Fatalf("ConnectionCount() = %d, want %d", got, tt.want)
			}
		})
	}
}
