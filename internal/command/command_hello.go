package command

import (
	"context"
	"encoding/binary"

	"github.com/mrimsu/mrimpelheim/internal/session"
	"github.com/mrimsu/mrimpelheim/pkg/mrim"
)

type c2sHello struct{}

func (*c2sHello) Run(ctx context.Context, head mrim.Header, _ []byte, sess *session.Session) error {
	if err := sess.AssertHello(); err != nil {
		return err
	}

	head = head.CloneS2C(mrim.S2CHelloAck, 4, head.Seq)
	data := make([]byte, 4)
	interval := sess.Interval()
	binary.LittleEndian.PutUint32(data, uint32(interval))

	if err := sess.Send(head, data); err != nil {
		return err
	}
	if err := sess.CompleteHello(); err != nil {
		return err
	}
	return nil
}
