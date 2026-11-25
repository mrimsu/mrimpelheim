package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/mrimsu/mrimpelheim/internal/server"
)

const (
	version         = "0.1"
	shutdownTimeout = 10 * time.Second
)

func main() {
	log.Printf("mrimpelheim %s", version)

	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	signals, stop := signal.NotifyContext(
		context.Background(), os.Interrupt, syscall.SIGTERM,
	)
	defer stop()

	srv, err := server.NewServer()
	if err != nil {
		return err
	}

	serveDone := make(chan struct{})
	go func() {
		defer close(serveDone)
		srv.Serve()
	}()

	select {
	case <-signals.Done():
		log.Print("Shutting down server")
	case <-serveDone:
		log.Print("Server stopped accepting connections")
	}

	stop()

	ctx, cancel := context.WithTimeout(context.Background(), shutdownTimeout)
	defer cancel()

	return srv.Shutdown(ctx)
}
