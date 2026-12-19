package chat

import (
	"errors"

	"github.com/Aditya-Ampar/PtoPSocketChat/internal/protocol"
)

type PendingMessage struct{
	Message protocol.Message
	Retries	int
}

type AckTracker struct{
	pending map[string]*PendingMessage
}

func NewAckTracker *AckTracker {
	return &AckTracker{
		pending: make(map[string]*PendingMessage),
	}
}

func (a *AckTracker) Track(msg protocol.Message) error {
	if _, exists := a.pending[msg.ID]; exists {
		return error.New("message alreay tracked")
	}

	a.pending[msg.ID] = &PendingMessage{
		Message: msg,
		Retries: 0,
	}

	return nil
}


func (a *AckTracker) Acknowledge(id string) error {
	if _, exists := a.pending[id]; !exists {
		return errors.New("unknown message ID")
	}

	delete(a.pending, id)
	return nil
}

func (a *AckTracker) Pending() []PendingMessage {
	result := make([]PendingMessage, 0, len(a.pending))

	for _, p := range a.pending {
		result = append(result, *p)
	}
	return result
}
