package main

import (
	"bufio"
	"encoding/hex"
	"io"
	"log"
	"net"
	"time"
)

const (
	MrimPort         = ":2041"
	MrimPingInterval = 10 * time.Second
	BufferSize       = 1024
)

func main() {
	sessions, err := NewSessionManager()
	if err != nil {
		log.Fatalf("Failed to initialize session manager: %s", err.Error())
	}

	listener, err := net.Listen("tcp", MrimPort)
	if err != nil {
		log.Fatalf("Failed to listen %s", MrimPort)
	}
	defer listener.Close()

	accept(listener, sessions)
}

func accept(listener net.Listener, sessions *SessionManager) {
	for {
		// TODO: limit connections
		conn, err := listener.Accept()
		if err != nil {
			log.Printf("Failed to accept connection: %v", err)
			continue
		}
		session, err := sessions.Initialize(conn, MrimPingInterval)
		if err != nil {
			log.Printf("Failed to initialize session: %s", err.Error())
			continue
		}
		go handle(session)
	}
}

func handle(session *Session) {
	log.Printf("Handling session %d...", session.ID())
	defer func() {
		log.Printf("Closing session %d...", session.ID())
		session.Conn.Close()
	}()

	reader := bufio.NewReader(session.Conn)
	buf := make([]byte, BufferSize)

	for {
		n, err := reader.Read(buf)
		if err != nil {
			if err != io.EOF {
				log.Printf("Failed to read data (session: %d): %s", session.ID(), err.Error())
			} else {
				log.Printf("Session (%d) ended", session.ID())
			}

			break
		}

		ok, err := IsMrimPacket(buf, n)
		if err != nil {
			log.Printf("Failed to vaildate packet (session: %d): %s", session.ID(), err.Error())
			break
		}
		if !ok {
			log.Printf("Session (%d) sent incorrect data:\n%s", session.ID(), hex.Dump(buf[:n]))
			break
		}

		var head MrimHeader
		read, err := DecodeMrimHeader(buf, n, &head)
		if err != nil {
			log.Printf("Session (%d) sent incorrect header: %s", session.ID(), err.Error())
			break
		}

		// TODO: implement a fragmented packet handling
		if head.Size != uint32(n-read) {
			log.Printf("Session (%d) sent incompleted packet: got %d, want at least %d", session.ID(), n, read+int(head.Size))
			break
		}
		if MrimHeaderSize+head.Size > BufferSize {
			log.Printf("Session (%d) sent too large packet: virtually got %d, want less than %d", session.ID(), MrimHeaderSize+head.Size, BufferSize)
			break
		}

		go func() {
			if err := execute(head, buf[MrimHeaderSize:MrimHeaderSize+head.Size], session); err != nil {
				log.Printf("Failed to execute command (session: %d): %s", session.ID(), err.Error())
			}
		}()
	}
}
