package session

import (
	"errors"
	"fmt"
	"net"
	"sync"
)

var (
	ErrSessionNotFound = errors.New("session not found")
)

type SessionManager struct {
	mu       sync.Mutex
	seq      int
	interval int
	sessions map[int]*Session
}

func NewSessionManager(interval int) *SessionManager {
	return &SessionManager{sessions: make(map[int]*Session), interval: interval}
}

func (m *SessionManager) Interval() int {
	return m.interval
}

func (m *SessionManager) Create(conn net.Conn) *Session {
	m.mu.Lock()
	defer m.mu.Unlock()

	m.seq++
	sess := NewSession(m.seq, conn, m)
	m.sessions[sess.ID()] = sess

	return sess
}

func (m *SessionManager) Remove(sess *Session) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	id := sess.ID()
	if _, ok := m.sessions[id]; !ok {
		return fmt.Errorf("%w (%d)", ErrSessionNotFound, id)
	}
	delete(m.sessions, id)

	return nil
}

func (m *SessionManager) Snapshot() []*Session {
	m.mu.Lock()
	defer m.mu.Unlock()

	snapshot := make([]*Session, 0, len(m.sessions))
	for _, sess := range m.sessions {
		snapshot = append(snapshot, sess)
	}
	return snapshot
}
