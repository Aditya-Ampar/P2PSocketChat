package protocol

import (
	"bytes"
	"encoding/json"
)

type Frame struct {
	Type    string   `json:"type"`
	Message *Message `json:"message,omitempty"`
	Ack     *Ack     `json:"ack,omitempty"`
}

const (
	FrameMessage = "message"
	FrameAck     = "ack"
)

func Encode(f Frame) ([]byte, error) {
	data, err := json.Marshal(f)
	if err != nil {
		return nil, err
	}

	if len(data) > MaxMessageSize {
		return nil, ErrMessageTooLarge
	}

	return append(data, '\n'), nil
}

func Decode(data []byte) (Frame, error) {
	var f Frame

	if len(data) > MaxMessageSize {
		return f, ErrMessageTooLarge
	}

	decoder := json.NewDecoder(bytes.NewReader(data))

	if err := decoder.Decode(&f); err != nil {
		return f, ErrInvalidFrame
	}

	switch f.Type {
	case FrameMessage:
		if f.Message == nil || f.Ack != nil {
			return f, ErrInvalidFrame
		}

		if err := f.Message.Validate(); err != nil {
			return f, err
		}

	case FrameAck:
		if f.Ack == nil || f.Message != nil {
			return f, ErrInvalidFrame
		}

		if f.Ack.MessageID == "" {
			return f, ErrInvalidFrame
		}

	default:
		return f, ErrInvalidFrame
	}

	return f, nil
}
