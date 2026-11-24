package main

import (
	"fmt"
	"log"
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
		return session.TriggerPing()
	default:
		return fmt.Errorf("unsupported command 0x%x", head.Cmd)
	}
}

func c2sHello(head MrimHeader, session *Session) error {
	if err := session.CheckHello(); err != nil {
		return err
	}

	head = head.CloneForResponse(MrimS2CHelloAck, 4, false)
	data := make([]byte, 4)
	interval := session.Interval()
	MrimEndian.PutUint32(data, uint32(interval))

	if err := session.SendResponse(head, data); err != nil {
		return err
	}
	if err := session.CompleteHello(); err != nil {
		return err
	}
	return nil
}
