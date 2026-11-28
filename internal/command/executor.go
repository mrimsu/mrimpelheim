package command

import (
	"context"
	"errors"
	"fmt"
	"log"
	"time"

	"github.com/mrimsu/mrimpelheim/internal/account"
	"github.com/mrimsu/mrimpelheim/internal/session"
	"github.com/mrimsu/mrimpelheim/pkg/mrim"
)

const executionTimeout = 1 * time.Minute

type Executor struct {
	accounts *account.Store
	commands map[mrim.Code]Command
}

var (
	ErrAlreadyRegistered  = errors.New("command already registered")
	ErrUnsupportedCommand = errors.New("unsupported command")
)

func NewExecutor(accounts *account.Store) (*Executor, error) {
	executor := Executor{
		accounts: accounts,
		commands: make(map[mrim.Code]Command),
	}

	if err := executor.registerBuiltins(); err != nil {
		return nil, err
	}

	return &executor, nil
}

func (e *Executor) registerBuiltins() error {
	if err := e.Register(mrim.C2SHello, &c2sHello{}); err != nil {
		return err
	}
	if err := e.Register(mrim.C2SPing, &c2sPing{}); err != nil {
		return err
	}

	c2sLogin := newC2SLogin(e.accounts)
	if err := e.Register(mrim.C2SLogin2, c2sLogin); err != nil {
		return err
	}

	return nil
}

func (e *Executor) Register(code mrim.Code, cmd Command) error {
	if _, exists := e.commands[code]; exists {
		return fmt.Errorf("%w (code: 0x%08x)", ErrAlreadyRegistered, code)
	}
	e.commands[code] = cmd
	return nil
}

func (e *Executor) Execute(ctx context.Context, head mrim.Header, data []byte, sess *session.Session) (err error) {
	cmd, ok := e.commands[head.Cmd]
	if !ok {
		return fmt.Errorf("%w 0x%08x", ErrUnsupportedCommand, head.Cmd)
	}

	commandCtx, cancel := context.WithTimeout(ctx, executionTimeout)
	defer cancel()

	log.Printf("Command: 0x%08x, sequence: 0x%08x, session: %d", head.Cmd, head.Seq, sess.ID())
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("panic happened: %v", r)
		}
	}()
	if err := cmd.Run(commandCtx, head, data, sess); err != nil {
		if errors.Is(err, ErrUnimplemented) {
			return fmt.Errorf("%w 0x%08x", ErrUnimplemented, head.Cmd)
		}
		return err
	}
	return nil
}
