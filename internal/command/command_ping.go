package command

import (
	"github.com/mrimsu/mrimpelheim/internal/session"
	"github.com/mrimsu/mrimpelheim/pkg/mrim"
)

func c2sPingCmd(_ mrim.Header, _ []byte, sess *session.Session) error {
	return sess.RefreshReadTimeout()
}
