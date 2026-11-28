package command

import (
	"context"
	"errors"

	"github.com/mrimsu/mrimpelheim/internal/session"
	"github.com/mrimsu/mrimpelheim/pkg/mrim"
)

var ErrUnimplemented = errors.New("unimplemented command")

type Command interface {
	Run(context.Context, mrim.Header, []byte, *session.Session) error
}
