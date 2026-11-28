package session

import (
	"errors"
	"fmt"
	"net"
	"time"

	"github.com/mrimsu/mrimpelheim/pkg/mrim"
)

const (
	idleTimeoutMultipler = 3
)

var (
	ErrHelloTwice     = errors.New("client sent hello twice")
	ErrMustHelloFirst = errors.New("client must say hello first")
	ErrHelloComplete  = errors.New("failed to complete hello")
	ErrRefreshFailed  = errors.New("read timeout refresh failed")
	ErrSendFailed     = errors.New("failed to send")
	ErrCloseFailed    = errors.New("failed to close")
)

type Session struct {
	Conn    net.Conn
	AccID   int
	id      int
	hello   bool
	manager *Manager
}

func NewSession(id int, conn net.Conn, manager *Manager) *Session {
	return &Session{id: id, Conn: conn, manager: manager}
}

func (s *Session) ID() int {
	return s.id
}

func (s *Session) Interval() int {
	return s.manager.Interval()
}

func (s *Session) AssertHello() error {
	if s.hello {
		return ErrHelloTwice
	}
	return nil
}

func (s *Session) CompleteHello() error {
	if s.hello {
		return ErrHelloTwice
	}
	s.hello = true
	return s.RefreshReadTimeout()
}

func (s *Session) RefreshReadTimeout() error {
	if !s.hello {
		return ErrMustHelloFirst
	}
	timeout := time.Duration(
		idleTimeoutMultipler * s.manager.Interval(),
	)
	timeout *= time.Second
	if err := s.Conn.SetReadDeadline(time.Now().Add(timeout)); err != nil {
		return fmt.Errorf("%w: %w", ErrRefreshFailed, err)
	}
	return nil
}

func (s *Session) Send(head mrim.Header, data []byte) error {
	if len(data) != int(head.Size) {
		return fmt.Errorf("%w: incorrect data size: got %d, want %d", ErrSendFailed, len(data), head.Size)
	}
	buf := make([]byte, mrim.HeaderSize+head.Size)
	if err := mrim.EncodeHeader(head, 0, &buf); err != nil {
		return fmt.Errorf("%w: %w", ErrSendFailed, err)
	}
	copy(buf[mrim.HeaderSize:mrim.HeaderSize+head.Size], data[0:head.Size])
	n, err := s.Conn.Write(buf)
	if err != nil {
		return fmt.Errorf("%w: %w", ErrSendFailed, err)
	}
	if n != len(buf) {
		return fmt.Errorf("%w: short write: wrote %d of %d bytes", ErrSendFailed, n, len(buf))
	}
	return nil
}

func (s *Session) Close() error {
	closeErr := s.Conn.Close()
	if errors.Is(closeErr, net.ErrClosed) {
		closeErr = nil
	}

	if err := errors.Join(closeErr, s.manager.Remove(s)); err != nil {
		return fmt.Errorf("%w: %w", ErrCloseFailed, err)
	}
	return nil
}
