package main

import (
	"errors"
	"net"
	"sync/atomic"
	"time"
)

type SessionID uint64

type Session struct {
	Conn     net.Conn
	Interval time.Duration
	id       SessionID
	hello    bool
	ping     time.Time
}

type SessionManager struct {
	seq      atomic.Uint64
	sessions []*Session
}

func NewSessionManager() (*SessionManager, error) {
	return &SessionManager{}, nil
}

func (m *SessionManager) Initialize(conn net.Conn, interval time.Duration) (*Session, error) {
	s := &Session{
		Conn:     conn,
		Interval: interval,
		id:       SessionID(m.seq.Add(1)),
		hello:    false,
		ping:     time.Now().UTC(),
	}

	m.sessions = append(m.sessions, s)
	return s, nil
}

func (s *Session) ID() SessionID {
	return s.id
}

func (s *Session) Hello() error {
	if s.hello {
		return errors.New("client says hello twice, abnormal behaviour")
	}

	s.hello = !s.hello
	return nil
}

func (s *Session) Ping() error {
	if !s.hello {
		return errors.New("client must say hello first")
	}

	s.ping = time.Now().UTC()
	return nil
}

func (s *Session) IsAlive() bool {
	deadline := time.Now().UTC().Add(s.Interval)
	return s.ping.Before(deadline)
}
