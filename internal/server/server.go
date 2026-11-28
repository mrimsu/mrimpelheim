package server

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
	"log"
	"net"
	"sync"
	"time"

	"github.com/mrimsu/mrimpelheim/internal/command"
	"github.com/mrimsu/mrimpelheim/internal/config"
	"github.com/mrimsu/mrimpelheim/internal/session"
	"github.com/mrimsu/mrimpelheim/pkg/mrim"
)

var ErrListenFailed = errors.New("failed to listen")

const (
	BufferSize         = 1024
	initialReadTimeout = 30 * time.Second
)

type Server struct {
	listener net.Listener
	manager  *session.Manager
	executor *command.Executor

	ctx    context.Context
	cancel context.CancelFunc

	stopping   chan struct{}
	acceptDone chan struct{}
	handlers   sync.WaitGroup
}

func NewServer(cfg config.Config, executor *command.Executor, manager *session.Manager) (*Server, error) {
	listener, err := net.Listen("tcp", cfg.ListenAddr)
	if err != nil {
		return nil, fmt.Errorf("%w %s: %w", ErrListenFailed, cfg.ListenAddr, err)
	}

	ctx, cancel := context.WithCancel(context.Background())

	return &Server{
		listener:   listener,
		manager:    manager,
		executor:   executor,
		ctx:        ctx,
		cancel:     cancel,
		stopping:   make(chan struct{}),
		acceptDone: make(chan struct{}),
	}, nil
}

// Call Serve exactly once for each Server.
func (s *Server) Serve() {
	defer close(s.acceptDone)

	for !s.isStopping() {
		// TODO: limit connections
		conn, err := s.listener.Accept()
		if err != nil {
			if errors.Is(err, net.ErrClosed) {
				log.Printf("Listener was closed gracefully")
				return
			}

			log.Printf("Failed to accept connection: %v", err)
			continue
		}

		sess := s.manager.Create(conn)
		s.handlers.Add(1)

		go func() {
			defer s.handlers.Done()
			s.handle(sess)
		}()
	}
}

func (s *Server) handle(sess *session.Session) {
	log.Printf("Handling session %d", sess.ID())

	defer func() {
		if err := sess.Close(); err != nil {
			log.Printf("Failed to close session %d: %v", sess.ID(), err)
		}
		log.Printf("Handled session %d", sess.ID())
	}()

	if err := sess.Conn.SetReadDeadline(time.Now().Add(initialReadTimeout)); err != nil {
		if !s.isStopping() {
			log.Printf("Failed to set initial read deadline: %v", err)
		}
		return
	}

	r := bufio.NewReader(sess.Conn)
	const limit = BufferSize - mrim.HeaderSize

	for !s.isStopping() {
		head, data, err := s.readPacket(r, limit)
		if s.isStopping() || err == io.EOF {
			return // connection closed
		}
		if err != nil {
			log.Printf("Failed to read packet (session: %d): %v", sess.ID(), err)
			return
		}
		if err := s.executor.Execute(s.ctx, head, data, sess); err != nil {
			log.Printf("Failed to execute command (session: %d): %v", sess.ID(), err)

			if errors.Is(err, session.ErrRefreshFailed) ||
				errors.Is(err, session.ErrSendFailed) {
				return
			}
		}
	}
}

func (s *Server) readPacket(r io.Reader, limit int) (mrim.Header, []byte, error) {
	var head mrim.Header
	var buf [mrim.HeaderSize]byte
	if _, err := io.ReadFull(r, buf[:]); err != nil {
		return head, nil, err
	}
	if err := mrim.DecodeHeader(buf[:], 0, &head); err != nil {
		return head, nil, fmt.Errorf("failed to decode header: %w", err)
	}
	if head.Size > uint32(limit) {
		return head, nil, fmt.Errorf("payload too large: got %d, limit %d", head.Size, limit)
	}
	data := make([]byte, head.Size)
	if _, err := io.ReadFull(r, data); err != nil {
		if err == io.EOF {
			err = io.ErrUnexpectedEOF
		}
		return head, nil, fmt.Errorf("failed to read data: %w", err)
	}
	return head, data, nil
}

func (s *Server) isStopping() bool {
	select {
	case <-s.stopping:
		return true
	default:
		return false
	}
}

// Call Shutdown exactly once for each Server.
func (s *Server) Shutdown(ctx context.Context) error {
	s.cancel()
	close(s.stopping)

	listenerErr := s.listener.Close()
	if errors.Is(listenerErr, net.ErrClosed) {
		listenerErr = nil
	}

	select {
	case <-s.acceptDone:
		// server stopped accepting connections
	case <-ctx.Done():
		for _, sess := range s.manager.Snapshot() {
			_ = sess.Conn.Close()
		}
		return errors.Join(listenerErr, ctx.Err())
	}

	s.gracefulClose(s.manager.Snapshot())

	drained := make(chan struct{})
	go func() {
		s.handlers.Wait()
		close(drained)
	}()

	select {
	case <-drained:
		return listenerErr
	case <-ctx.Done():
		for _, sess := range s.manager.Snapshot() {
			_ = sess.Conn.Close()
		}
		return errors.Join(listenerErr, ctx.Err())
	}
}

func (s *Server) gracefulClose(snapshot []*session.Session) {
	for _, sess := range snapshot {
		conn, ok := sess.Conn.(*net.TCPConn)
		if !ok {
			_ = sess.Conn.Close()
			continue
		}
		if err := conn.CloseRead(); err != nil {
			_ = conn.Close() // close socket if can't close read
		}
	}
}
