package transport

import (
	"bufio"
	"errors"
	"net"
	"sync"

	"github.com/Aditya-Ampar/PtoPSocketChat/internal/chat"
)

type TCPTransport struct {
	conn   net.Conn
	reader *bufio.Reader

	writeMu sync.Mutex
	readMu  sync.Mutex

	maxFrameSize int
}

func NewTCP(conn net.Conn, maxFrameSize int) *TCPTransport {
	return &TCPTransport{
		conn:         conn,
		reader:       bufio.NewReader(conn),
		maxFrameSize: maxFrameSize,
	}
}

func (t *TCPTransport) Send(data []byte) error {
	if len(data) > t.maxFrameSize {
		return errors.New("frame too large")
	}

	t.writeMu.Lock()

	defer t.writeMu.Unlock()

	for len(data) > 0 {
		n, err := t.conn.Write(data)

		if err != nil {
			return err
		}

		if n == 0 {
			return errors.New("connection closed during write")
		}

		data = data[n:]
	}

	return nil
}

func (t *TCPTransport) Receive() ([]byte, error) {
	t.readMu.Lock()
	defer t.readMu.Unlock()

	var result []byte

	for {
		part, err := t.reader.ReadSlice('\n')

		if len(result)+len(part) > t.maxFrameSize {
			return nil, errors.New("frame too large")
		}

		result = append(result, part...)

		if err == nil {
			return result, nil
		}

		if !errors.Is(err, bufio.ErrBufferFull) {
			return nil, err
		}
	}
}

func (t *TCPTransport) Close() error {
	return t.conn.Close()
}

var _ chat.Transport = (*TCPTransport)(nil)
