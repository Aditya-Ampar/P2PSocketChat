package chat

import (
	"errors"
	"sync"
	"time"

	"github.com/Aditya-Ampar/PtoPSocketChat/internal/protocol"
)

var (
	ErrUnknownMessage        = errors.New("Unknown Message ID")
	ErrMessageAlreadyTracked = errors.New("message already tracked")
)

type PendingMessage struct {
	Message  protocol.Message
	Retries  int
	LastSent time.Time
}

type AckTracker struct {
	mu      sync.Mutex
	pending map[string]*PendingMessage
}

func NewAckTracker() *AckTracker {
	return &AckTracker{
		pending: make(map[string]*PendingMessage),
	}
}

func (a *AckTracker) Track(msg protocol.Message) error {
	a.mu.Lock()
	defer a.mu.Unlock()
	if _, exists := a.pending[msg.ID]; exists {
		return ErrMessageAlreadyTracked
	}

	a.pending[msg.ID] = &PendingMessage{
		Message:  msg,
		Retries:  0,
		LastSent: time.Now(),
	}

	return nil
}

func (a *AckTracker) Acknowledge(id string) error {
	a.mu.Lock()
	defer a.mu.Unlock()

	if _, exists := a.pending[id]; !exists {
		return errors.New("unknown message ID")
	}

	delete(a.pending, id)
	return nil
}

func (a *AckTracker) Pending() []PendingMessage {

	a.mu.Lock()
	defer a.mu.Unlock()

	result := make([]PendingMessage, 0, len(a.pending))

	for _, p := range a.pending {
		result = append(result, *p)
	}
	return result
}

func (a *AckTracker) TimedOut(timeout time.Duration) []PendingMessage {
	a.mu.Lock()
	defer a.mu.Unlock()
	var timedoutMessages []PendingMessage
	for _, msgs := range a.pending {
		if time.Since(msgs.LastSent) > timeout {
			timedoutMessages = append(timedoutMessages, *msgs)
		}
	}
	return timedoutMessages
}

func (a *AckTracker) MarkRetransmitted(id string) error {
	a.mu.Lock()
	defer a.mu.Unlock()
	pending, exists := a.pending[id]

	if !exists {
		return ErrUnknownMessage
	}

	pending.Retries++
	pending.LastSent = time.Now()

	return nil
}
