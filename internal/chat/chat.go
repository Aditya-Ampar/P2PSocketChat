package chat

import (
	"fmt"
	"sync"
	"time"

	"github.com/Aditya-Ampar/PtoPSocketChat/internal/protocol"
)

type Chat struct {
	transport Transport
	queue     *MessageQueue
	incoming  *MessageQueue
	tracker   *AckTracker
	flow      *FlowController

	seenMu sync.Mutex
	seen   map[string]struct{}
}

func New(t Transport) (*Chat, error) {

	queue, err := NewMessageQueue(100)
	if err != nil {
		return nil, err
	}

	incoming, err := NewMessageQueue(100)
	if err != nil {
		return nil, err
	}

	return &Chat{
		transport: t,
		queue:     queue,
		incoming:  incoming,
		tracker:   NewAckTracker(),
		flow:      NewFlowController(5),
		seen:      make(map[string]struct{}),
	}, nil
}

func (c *Chat) SendMessage(msg protocol.Message) error {
	if err := msg.Validate(); err != nil {
		return err
	}

	if err := c.queue.Enqueue(msg); err != nil {
		return err
	}

	return nil

}

func (c *Chat) Start() <-chan error {
	errCh := make(chan error, 2)

	go func() {
		errCh <- c.SendLoop()
	}()

	go func() {
		errCh <- c.receiveLoop()
	}()

	return errCh
}

func (c *Chat) SendLoop() error {
	for {
		msg, err := c.queue.Dequeue()
		if err != nil {
			return err
		}

		for !c.flow.OnSend() {
			time.Sleep(50 * time.Millisecond)
		}

		frame := protocol.Frame{
			Type:    protocol.FrameMessage,
			Message: &msg,
		}

		data, err := protocol.Encode(frame)
		if err != nil {
			c.flow.OnAck()
			return fmt.Errorf("encode message: %w", err)
		}
		if err := c.tracker.Track(msg); err != nil {
			c.flow.OnAck()
			return fmt.Errorf("track message: %w", err)
		}

		if err := c.transport.Send(data); err != nil {
			if ackErr := c.tracker.Acknowledge(msg.ID); ackErr == nil {
				c.flow.OnAck()
			}
			return fmt.Errorf("send message: %w", err)
		}
	}
}

func (c *Chat) receiveLoop() error {
	for {
		data, err := c.transport.Receive()
		if err != nil {
			return fmt.Errorf("receive frame: %w", err)
		}

		frame, err := protocol.Decode(data)
		if err != nil {
			return fmt.Errorf("decode frame: %w", err)
		}

		switch frame.Type {
		case protocol.FrameMessage:
			if err := c.handleMessage(*frame.Message); err != nil {
				return err
			}

		case protocol.FrameAck:
			// Only release a slot when this is a valid,
			// previously unacknowledged message.
			if err := c.tracker.Acknowledge(frame.Ack.MessageID); err == nil {
				c.flow.OnAck()
			}
		}
	}
}

func (c *Chat) handleMessage(msg protocol.Message) error {
	c.seenMu.Lock()
	_, duplicate := c.seen[msg.ID]
	c.seenMu.Unlock()

	if !duplicate {
		// Only ACK after successfully accepting the message.
		if err := c.incoming.Enqueue(msg); err != nil {
			return fmt.Errorf("enqueue incoming message: %w", err)
		}

		c.seenMu.Lock()
		c.seen[msg.ID] = struct{}{}
		c.seenMu.Unlock()
	}

	// Even duplicates must be ACKed. The original ACK
	// may have been lost.
	ackFrame := protocol.Frame{
		Type: protocol.FrameAck,
		Ack: &protocol.Ack{
			MessageID: msg.ID,
		},
	}

	data, err := protocol.Encode(ackFrame)
	if err != nil {
		return fmt.Errorf("encode ACK: %w", err)
	}

	if err := c.transport.Send(data); err != nil {
		return fmt.Errorf("send ACK: %w", err)
	}

	return nil
}

func (c *Chat) ReceiveMessage() (protocol.Message, error) {
	return c.incoming.Dequeue()
}
