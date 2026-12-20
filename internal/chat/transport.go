package chat

type Transport interface {
	Send(data []byte) error

	Receive() ([]byte, error)

	Close() error
}
