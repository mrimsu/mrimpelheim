package main

import (
	"fmt"
	"log"
	"time"
)

const (
	MrimC2SHello    = 0x1001
	MrimS2CHelloAck = 0x1002
	MrimC2SPing     = 0x1006
)

func execute(head MrimHeader, data []byte, session *Session) error {
	defer log.Printf("Received command: 0x%x, sequence: 0x%x (session: %d)", head.Cmd, head.Seq, session.ID())

	switch head.Cmd {
	case MrimC2SHello:
		return c2sHello(head, session)
	case MrimC2SPing:
		return session.Ping()
	default:
		return fmt.Errorf("unsupported command 0x%x", head.Cmd)
	}
}

func c2sHello(head MrimHeader, session *Session) error {
	if err := session.Hello(); err != nil {
		return err
	}

	ack := make([]byte, MrimHeaderSize)
	head = head.MakeReply(MrimS2CHelloAck, 4, false)
	if _, err := EncodeMrimHeader(head, &ack, len(ack)); err != nil {
		return err
	}

	interval := session.Interval / time.Second // 1 = second
	ack = MrimEndian.AppendUint32(ack, uint32(interval))

	if _, err := session.Conn.Write(ack); err != nil {
		return err
	}

	return nil
}
