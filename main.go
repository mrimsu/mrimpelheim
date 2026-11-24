package main

import (
	"bufio"
	"errors"
	"io"
	"log"
	"net"
	"time"
)

const (
	MrimPort             = ":2041"
	MrimHandshakeTimeout = 30 * time.Second
	MrimPingInterval     = 10 * time.Second
	BufferSize           = 1024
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
			if errors.Is(err, net.ErrClosed) {
				log.Printf("Listener was closed gracefully")
				return
			}

			log.Printf("Failed to accept connection: %v", err)
			continue
		}

		session, err := sessions.NewSession(conn, MrimPingInterval)
		if err != nil {
			log.Printf("Failed to initialize session: %v", err)
			continue
		}

		go handle(session)
	}
}

func handle(session *Session) {
	log.Printf("Handling session %d", session.ID())

	defer func() {
		session.Close()
		log.Printf("Session %d closed", session.ID())
	}()

	if err := session.Conn.SetReadDeadline(time.Now().Add(MrimHandshakeTimeout)); err != nil {
		log.Printf("Failed to set handshake deadline (session: %d): %v", session.ID(), err)
		return
	}

	r := bufio.NewReader(session.Conn)
	const limit = BufferSize - MrimHeaderSize

	for {
		head, data, err := ReadMrimPacket(r, limit)
		if err == io.EOF {
			return // connection closed by a client
		}
		if err != nil {
			log.Printf("Failed to read packet (session: %d): %v", session.ID(), err)
			return
		}
		if err := execute(head, data, session); err != nil {
			log.Printf("Failed to execute command (session: %d): %v", session.ID(), err)

			if errors.Is(err, ErrRefreshReadTimeout) || errors.Is(err, ErrSendResponse) {
				return
			}
		}
	}
}
