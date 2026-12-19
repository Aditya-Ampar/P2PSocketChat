package chat

import (
	"context"
)

type Transport interface {
	Send(data []byte) error

	Recieve() ([]byte,error)

	Close() error
}
