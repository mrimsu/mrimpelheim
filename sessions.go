package main

import (
	"errors"
	"fmt"
	"net"
	"sync"
	"time"
)

const MrimIdleTimeoutMultipler = 3

var (
	ErrRefreshReadTimeout = errors.New("refresh read timeout")
	ErrSendResponse       = errors.New("response send error")
)

type SessionID uint64

type Session struct {
	Conn     net.Conn
	id       SessionID
	interval time.Duration
	hello    bool
	ping     time.Time
	manager  *SessionManager
}

type SessionManager struct {
	mu       sync.Mutex
	seq      SessionID
	sessions map[SessionID]*Session
}

func NewSessionManager() (*SessionManager, error) {
	return &SessionManager{sessions: make(map[SessionID]*Session)}, nil
}

func (m *SessionManager) NewSession(conn net.Conn, interval time.Duration) (*Session, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	m.seq++
	session := &Session{
		Conn:     conn,
		id:       m.seq,
		interval: interval,
		manager:  m,
	}
	m.sessions[session.id] = session

	return session, nil
}

func (m *SessionManager) RemoveSession(session *Session) {
	m.mu.Lock()
	defer m.mu.Unlock()

	delete(m.sessions, session.ID())
}

func (s *Session) ID() SessionID {
	return s.id
}

func (s *Session) Interval() int {
	return int(s.interval / time.Second)
}

func (s *Session) Close() error {
	defer s.manager.RemoveSession(s)
	return s.Conn.Close()
}

func (s *Session) CheckHello() error {
	if s.hello {
		return errors.New("client already sent hello")
	}
	return nil
}

func (s *Session) CompleteHello() error {
	s.hello = true
	return s.TriggerPing() // to refresh the read timeout
}

func (s *Session) TriggerPing() error {
	if !s.hello {
		return errors.New("client must say hello first")
	}
	timeout := MrimIdleTimeoutMultipler * s.interval
	if err := s.Conn.SetReadDeadline(time.Now().Add(timeout)); err != nil {
		return fmt.Errorf("%w: %w", ErrRefreshReadTimeout, err)
	}
	return nil
}

func (s *Session) SendResponse(head MrimHeader, data []byte) error {
	if len(data) != int(head.Size) {
		return fmt.Errorf("%w: incorrect data size", ErrSendResponse)
	}
	buf := make([]byte, MrimHeaderSize+head.Size)
	if _, err := EncodeMrimHeader(head, &buf, MrimHeaderSize); err != nil {
		return fmt.Errorf("%w: %w", ErrSendResponse, err)
	}
	copy(buf[MrimHeaderSize:MrimHeaderSize+head.Size], data[0:head.Size])
	if _, err := s.Conn.Write(buf); err != nil {
		return fmt.Errorf("%w: %w", ErrSendResponse, err)
	}
	return nil
}
