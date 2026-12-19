package chat

import (
	"errors"
	"github.com/Aditya-Ampar/PtoPSocketChat/internal/protocol"
)

var ErrQueueFull = errors.New("message queue full")

type MessageQueue struct {
	messages	chan	protocol.Message
}

func NewMessageQueue(capacity int) *MessageQueue {
	return &MessageQueue{ 
		message: make(chan protocol.Message, capacity),
	}
}

func (q *MessageQueue) Enqueue(msg protocol.Message) error {
	select {
	case q.message <- msg:
		return nil
	default:
		return ErrQueueFull
	}
}

func (q *MessageQueue) Dequeue() (protocol.Message, error) {
	select {
	case msg := <- q.messages:
		return msg, nil
	default:
		return protocol.Message{}, errors.New("queue empty")
	}
}

func (q *MessageQueue) Len() int {
	return len(q.messages)
}
