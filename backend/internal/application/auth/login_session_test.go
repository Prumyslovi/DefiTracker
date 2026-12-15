package auth

import (
	"errors"
	"testing"
)

func TestLoginSessionAllowsTwoAttempts(t *testing.T) {
	manager := NewLoginSessions()
	id, _, err := manager.Create("user@example.com", "127.0.0.1")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := manager.Begin(id); err != nil {
		t.Fatal(err)
	}
	remaining, gone := manager.Finish(id, false)
	if gone || remaining != 1 {
		t.Fatalf("first failure: remaining=%d gone=%v", remaining, gone)
	}
	if _, err := manager.Begin(id); err != nil {
		t.Fatal(err)
	}
	remaining, gone = manager.Finish(id, false)
	if !gone || remaining != 0 {
		t.Fatalf("second failure: remaining=%d gone=%v", remaining, gone)
	}
	if _, err := manager.Begin(id); !errors.Is(err, ErrLoginSessionNotFound) {
		t.Fatalf("expected expired session, got %v", err)
	}
}

func TestLoginSessionRejectsConcurrentUse(t *testing.T) {
	manager := NewLoginSessions()
	id, _, err := manager.Create("user@example.com", "")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := manager.Begin(id); err != nil {
		t.Fatal(err)
	}
	if _, err := manager.Begin(id); !errors.Is(err, ErrLoginSessionBusy) {
		t.Fatalf("expected busy session, got %v", err)
	}
	manager.Abort(id)
	if _, err := manager.Begin(id); err != nil {
		t.Fatalf("session should be reusable after abort: %v", err)
	}
}
