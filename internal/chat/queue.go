package chat

import (
	"errors"
	"github.com/Aditya-Ampar/PtoPSocketChat/internal/protocol"
)

var (
	ErrQueueFull  = errors.New("message queue full")
	ErrQueueEmpty = errors.New("message queue empty")
)

type MessageQueue struct {
	messages chan protocol.Message
}

func NewMessageQueue(capacity int) (*MessageQueue, error) {
	if capacity <= 0 {
		return nil, errors.New("queue capacity must be positive")
	}
	return &MessageQueue{
		messages: make(chan protocol.Message, capacity),
	}, nil
}

func (q *MessageQueue) Enqueue(msg protocol.Message) error {
	select {
	case q.messages <- msg:
		return nil
	default:
		return ErrQueueFull
	}
}

func (q *MessageQueue) Dequeue() (protocol.Message, error) {
	select {
	case msg := <-q.messages:
		return msg, nil
	default:
		return protocol.Message{}, ErrQueueEmpty
	}
}

func (q *MessageQueue) Len() int {
	return len(q.messages)
}
