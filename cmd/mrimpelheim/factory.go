package main

import (
	"context"
	"fmt"
	"time"

	"github.com/jmoiron/sqlx"
	"github.com/mrimsu/mrimpelheim/internal/account"
	"github.com/mrimsu/mrimpelheim/internal/command"
	"github.com/mrimsu/mrimpelheim/internal/config"
	"github.com/mrimsu/mrimpelheim/internal/database"
	"github.com/mrimsu/mrimpelheim/internal/server"
	"github.com/mrimsu/mrimpelheim/internal/session"
)

type mrimpelheim struct {
	cfg      config.Config
	db       *sqlx.DB
	manager  *session.Manager
	executor *command.Executor
}

func newMrimpelheim(configName string) (*mrimpelheim, error) {
	cfg, err := config.ReadConfig(configName)
	if err != nil {
		return nil, fmt.Errorf("failed to load config: %w", err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	db, err := database.Connect(ctx, cfg.DatabaseURL)
	if err != nil {
		return nil, fmt.Errorf("failed to connect db: %w", err)
	}

	accounts := account.NewStore(db)

	executor, err := command.NewExecutor(accounts)
	if err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("failed to create executor: %w", err)
	}

	manager := session.NewManager(cfg)

	return &mrimpelheim{
		cfg:      cfg,
		db:       db,
		manager:  manager,
		executor: executor,
	}, nil
}

func (m *mrimpelheim) NewServer() (*server.Server, error) {
	return server.NewServer(m.cfg, m.executor, m.manager)
}

func (m *mrimpelheim) DBClose() error {
	return m.db.Close()
}
