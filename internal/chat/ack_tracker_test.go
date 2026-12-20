package chat

import (
	"errors"
	"github.com/Aditya-Ampar/PtoPSocketChat/internal/protocol"
	"testing"
)

func TestNewAckTracker(t *testing.T) {
	tracker := NewAckTracker()

	if tracker == nil {
		t.Fatal("Expected tracker, got nil")
	}

	if tracker.pending == nil {
		t.Fatal("Expected the pending map to initialized")
	}
}

func TestTrack(t *testing.T) {
	tracker := NewAckTracker()

	msg := protocol.Message{
		ID:       "msg-001",
		Username: "alice",
		Content:  "hello",
	}

	err := tracker.Track(msg)

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	pending, exists := tracker.pending[msg.ID]

	if !exists {
		t.Fatal("message was not added to the pending map")
	}

	if pending.Retries != 0 {
		t.Errorf("Expected 0 retrues got %d", pending.Retries)
	}
}

func TestTrackDuplicateID(t *testing.T) {
	tracker := NewAckTracker()
	msg := protocol.Message{
		ID:       "msg-001",
		Username: "alice",
		Content:  "hello",
	}

	err := tracker.Track(msg)

	if err != nil {
		t.Fatalf("first Track() unexpectedly failed: %v", err)
	}
	err = tracker.Track(msg)

	if !errors.Is(err, ErrMessageAlreadyTracked) {
		t.Fatalf("expected ErrMessageAlreadyTracked, got %v", err)
	}

}
