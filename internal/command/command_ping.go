package command

import (
	"context"

	"github.com/mrimsu/mrimpelheim/internal/session"
	"github.com/mrimsu/mrimpelheim/pkg/mrim"
)

type c2sPing struct{}

func (*c2sPing) Run(_ context.Context, _ mrim.Header, _ []byte, sess *session.Session) error {
	return sess.RefreshReadTimeout()
}
