package main

import (
	"fmt"
	"log"
	"net"

	"github.com/Aditya-Ampar/PtoPSocketChat/internal/chat"
	"github.com/Aditya-Ampar/PtoPSocketChat/internal/protocol"
	"github.com/Aditya-Ampar/PtoPSocketChat/internal/transport"
)

func main() {
	listener, err := net.Listen("tcp", "localhost:9003")

	if err != nil {
		log.Fatal(err)
	}

	defer listener.Close()

	fmt.Println("Waiting for peer on port 9003...")

	conn, err := listener.Accept()
	if err != nil {
		log.Fatal(err)
	}

	defer conn.Close()

	tcp := transport.NewTCP(
		conn,
		protocol.MaxMessageSize,
	)

	session, err := chat.New(tcp)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println("Peer Connected!")

	_ = session
}
