package command

import (
	"context"
	"crypto/md5"
	"crypto/subtle"
	"encoding/hex"
	"fmt"

	"github.com/mrimsu/mrimpelheim/internal/account"
	"github.com/mrimsu/mrimpelheim/internal/session"
	"github.com/mrimsu/mrimpelheim/pkg/mrim"
)

type c2sLogin struct {
	accounts *account.Store
}

func newC2SLogin(accounts *account.Store) *c2sLogin {
	return &c2sLogin{accounts: accounts}
}

func (c *c2sLogin) Run(ctx context.Context, head mrim.Header, data []byte, sess *session.Session) error {
	var err error

	switch head.Cmd {
	case mrim.C2SLogin2:
		err = c.login2(ctx, data, sess)
	default:
		err = ErrUnsupportedCommand
	}

	if err != nil {
		if sendErr := c.reject(head, sess); sendErr != nil {
			return sendErr
		}

		return err
	}

	if sendErr := c.acknowledge(head, sess); sendErr != nil {
		return sendErr
	}

	return err
}

func (c *c2sLogin) login2(ctx context.Context, data []byte, sess *session.Session) error {
	var p mrim.LoginPayload
	if _, err := mrim.DecodeLoginPayload(data, 0, &p); err != nil {
		return fmt.Errorf("%w: %w", ErrPayloadRead, err)
	}

	acc, err := c.accounts.GetByLogin(ctx, p.Login)
	if err != nil {
		return fmt.Errorf("%w: %w", ErrPayloadRead, err)
	}

	our, err := hex.DecodeString(acc.Password)
	if err != nil {
		return fmt.Errorf("%w: %w", ErrInternalError, err)
	}
	their := md5.Sum([]byte(p.Password))
	if subtle.ConstantTimeCompare(our, their[:]) != 1 {
		return ErrWrongPassword
	}

	sess.AccID = acc.ID
	return nil
}

func (c *c2sLogin) acknowledge(head mrim.Header, sess *session.Session) error {
	head = head.CloneS2C(mrim.S2CLoginAck, 0, head.Seq)

	if err := sess.Send(head, []byte{}); err != nil {
		return err
	}

	// TODO: user info, contact list

	return nil
}

func (c *c2sLogin) reject(head mrim.Header, sess *session.Session) error {
	head = head.CloneS2C(mrim.S2CLoginRej, 0, head.Seq)

	if err := sess.Send(head, []byte{}); err != nil {
		return err
	}

	// TODO: reject error as a payload

	return nil
}
