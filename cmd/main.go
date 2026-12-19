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
	listener, err := net.Listen("tcp", "8080")

	if err != nil {
		log.Fatal(err)
	}

	defer listener.Close()

	fmt.Println("Waiting for peer on port 8080...")

	conn, err := listener.Accept()
	if err != nil {
		log.Fatal(err)
	}

	defer conn.Close()

	tcp := transport.NewTCP(
		conn,
		protocol.MaxMessageSize
	)

	session := chat.New(tcp)

	fmt.Println("Peer Connected!")

	_ = session
}
