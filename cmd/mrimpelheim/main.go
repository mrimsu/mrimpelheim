package main

import (
	"context"
	"flag"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"
)

const (
	version           = "0.1"
	shutdownTimeout   = 10 * time.Second
	defaultConfigName = "/usr/local/etc/mrimpelheim/config.toml"
)

func main() {
	configName := flag.String(
		"config",
		defaultConfigName,
		"path to config file",
	)
	flag.Parse()

	log.Printf("mrimpelheim %s", version)

	if err := run(*configName); err != nil {
		log.Fatal(err)
	}
}

func run(configName string) error {
	m, err := newMrimpelheim(configName)
	if err != nil {
		return err
	}
	defer m.DBClose()

	signals, stop := signal.NotifyContext(
		context.Background(), os.Interrupt, syscall.SIGTERM,
	)
	defer stop()

	srv, err := m.NewServer()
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
