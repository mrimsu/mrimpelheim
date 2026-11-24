package main

import (
	"bufio"
	"io"
	"log"
	"net"
)

const (
	MrimPort   = ":2041"
	BufferSize = 1024
)

func main() {
	listener, err := net.Listen("tcp", MrimPort)
	if err != nil {
		log.Fatalf("Failed to listen %s", MrimPort)
	}
	defer listener.Close()

	accept(listener)
}

func accept(listener net.Listener) {
	for {
		// TODO: limit connections
		conn, err := listener.Accept()
		if err != nil {
			log.Printf("Failed to accept connection: %v", err)
			continue
		}
		go handle(conn)
	}
}

func handle(conn net.Conn) {
	log.Printf("Handling connection %v...", conn)
	defer func() {
		log.Printf("Closing connection %v...", conn)
		conn.Close()
	}()

	reader := bufio.NewReader(conn)
	buf := make([]byte, BufferSize)

	for {
		n, err := reader.Read(buf)
		if err != nil {
			if err != io.EOF {
				log.Printf("Failed to read connection %v: %s", conn, err.Error())
			} else {
				log.Printf("Connection (%v) ended", conn)
			}

			break
		}

		ok, err := IsMrimPacket(buf, n)
		if err != nil {
			log.Printf("Failed to vaildate packet: %s", err.Error())
			break
		}
		if !ok {
			log.Printf("Connection (%v) sent incorrect data", conn)
			break
		}

		var head MrimHeader
		read, err := DecodeMrimHeader(buf, n, &head)
		if err != nil {
			log.Printf("Connection (%v) sent incorrect header: %s", conn, err.Error())
			break
		}

		// TODO: implement a fragmented packet handling
		if head.Size != uint32(n-read) {
			log.Printf("Connection (%v) sent incompleted packet: got %d, want at least %d", conn, n, read+int(head.Size))
			break
		}
		if MrimHeaderSize+head.Size > BufferSize {
			log.Printf("Connection (%v) sent too large packet: virtually got %d, want less than %d", conn, MrimHeaderSize+head.Size, BufferSize)
			break
		}

		go func() {
			if err := execute(head, buf[MrimHeaderSize:MrimHeaderSize+head.Size], conn); err != nil {
				log.Printf("Failed to execute command from connection (%v): %s", conn, err.Error())
			}
		}()
	}
}
