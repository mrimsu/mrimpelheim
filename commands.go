package main

import (
	"fmt"
	"log"
	"net"
)

const (
	MrimC2SHello     = 0x1001
	MrimS2CHelloAck  = 0x1002
	MrimPingInterval = 10
)

func execute(head MrimHeader, data []byte, conn net.Conn) error {
	log.Printf("Command: 0x%x, order: 0x%x, connection: %v", head.Cmd, head.Order, conn)

	switch head.Cmd {
	case MrimC2SHello:
		return c2sHello(head, conn)
	default:
		return fmt.Errorf("unsupported command 0x%x", head.Cmd)
	}
}

func c2sHello(head MrimHeader, conn net.Conn) error {
	ack := make([]byte, MrimHeaderSize)

	head.Cmd = MrimS2CHelloAck
	head.Size = 4 // payload is a single UInt32 value (ping interval)

	// it's important to clear the sender info
	head.Addr = nil
	head.Port = 0

	if _, err := EncodeMrimHeader(head, &ack, len(ack)); err != nil {
		return err
	}

	ack = MrimEndian.AppendUint32(ack, MrimPingInterval) // in seconds

	if _, err := conn.Write(ack); err != nil {
		return err
	}

	return nil
}
