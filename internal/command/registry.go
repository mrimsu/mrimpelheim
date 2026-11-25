package command

import (
	"errors"
	"fmt"
	"log"
	"sync"

	"github.com/mrimsu/mrimpelheim/internal/session"
	"github.com/mrimsu/mrimpelheim/pkg/mrim"
)

type Command func(mrim.Header, []byte, *session.Session) error

type Registry struct {
	commands map[mrim.Code]Command
}

var (
	ErrAlreadyRegistered = errors.New("command already registered")
	ErrCmdNotFound       = errors.New("command not found")
)

var (
	registry *Registry
	once     sync.Once
)

func GetRegistry() *Registry {
	once.Do(func() {
		registry = &Registry{commands: make(map[mrim.Code]Command)}

		registry.Register(mrim.C2SHello, c2sHelloCmd)
		registry.Register(mrim.C2SPing, c2sPingCmd)
	})
	return registry
}

func (r *Registry) Register(code mrim.Code, cmd Command) error {
	if _, ok := r.commands[code]; ok {
		return ErrAlreadyRegistered
	}
	r.commands[code] = cmd
	return nil
}

func (r *Registry) Get(code mrim.Code) (Command, error) {
	if _, ok := r.commands[code]; !ok {
		return r.empty, fmt.Errorf("%w 0x%08x", ErrCmdNotFound, code)
	}
	return r.commands[code], nil
}

func (r *Registry) empty(_ mrim.Header, _ []byte, _ *session.Session) error {
	log.Panicf("empty impl was executed")
	return nil // needed to compile
}
