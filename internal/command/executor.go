package command

import (
	"errors"
	"fmt"
	"log"

	"github.com/mrimsu/mrimpelheim/internal/session"
	"github.com/mrimsu/mrimpelheim/pkg/mrim"
)

type Executor struct{}

func NewExecutor() *Executor {
	return &Executor{}
}

func (e *Executor) Execute(head mrim.Header, data []byte, sess *session.Session) (err error) {
	registry := GetRegistry()

	cmd, err := registry.Get(head.Cmd)
	if errors.Is(err, ErrCmdNotFound) {
		return err
	}

	defer log.Printf("Command: 0x%08x, sequence: 0x%08x, session: %d", head.Cmd, head.Seq, sess.ID())

	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("panic happened: %v", r)
		}
	}()

	return cmd(head, data, sess)
}
