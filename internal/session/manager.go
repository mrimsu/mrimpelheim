package session

import (
	"errors"
	"fmt"
	"net"
	"sync"

	"github.com/mrimsu/mrimpelheim/internal/config"
)

var (
	ErrSessionNotFound = errors.New("session not found")
)

type Manager struct {
	mu       sync.Mutex
	seq      int
	cfg      config.Config
	sessions map[int]*Session
}

func NewManager(cfg config.Config) *Manager {
	return &Manager{sessions: make(map[int]*Session), cfg: cfg}
}

func (m *Manager) Interval() int {
	return m.cfg.PingInterval
}

func (m *Manager) Create(conn net.Conn) *Session {
	m.mu.Lock()
	defer m.mu.Unlock()

	m.seq++
	sess := NewSession(m.seq, conn, m)
	m.sessions[sess.ID()] = sess

	return sess
}

func (m *Manager) Remove(sess *Session) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	id := sess.ID()
	if _, ok := m.sessions[id]; !ok {
		return fmt.Errorf("%w (%d)", ErrSessionNotFound, id)
	}
	delete(m.sessions, id)

	return nil
}

func (m *Manager) Snapshot() []*Session {
	m.mu.Lock()
	defer m.mu.Unlock()

	snapshot := make([]*Session, 0, len(m.sessions))
	for _, sess := range m.sessions {
		snapshot = append(snapshot, sess)
	}
	return snapshot
}
