package account

import (
	"context"
	"errors"
	"fmt"

	"github.com/jmoiron/sqlx"
)

const (
	getByLoginQuery = `
    SELECT id, login, password FROM account
    WHERE login = ? LIMIT 1
    `
	createQuery = `
    INSERT INTO account (login, password)
    VALUES (?, ?)
    `
	updateQuery = `
    UPDATE account
    SET login = ?, password = ?
    WHERE id = ?
    `
)

var (
	ErrNotFound = errors.New("account not found")
	ErrCreate   = errors.New("failed to create account")
	ErrUpdate   = errors.New("failed to update account")
)

type Store struct {
	db *sqlx.DB
}

func NewStore(db *sqlx.DB) *Store {
	return &Store{db: db}
}

func (s *Store) GetByLogin(ctx context.Context, login string) (*Account, error) {
	var acc Account
	if err := s.db.GetContext(ctx, &acc, getByLoginQuery, login); err != nil {
		return nil, fmt.Errorf("%w (login: %s): %w", ErrNotFound, login, err)
	}
	return &acc, nil
}

func (s *Store) Create(ctx context.Context, dto AccountDTO) (*Account, error) {
	res, err := s.db.ExecContext(ctx, createQuery, dto.Login, dto.Password)
	if err != nil {
		return nil, fmt.Errorf("%w: %w", ErrCreate, err)
	}
	id, err := res.LastInsertId()
	if err != nil {
		return nil, fmt.Errorf("%w: %w", ErrCreate, err)
	}
	return &Account{ID: int(id), baseAccount: dto.baseAccount}, nil
}

func (s *Store) Update(ctx context.Context, id int, dto AccountDTO) error {
	if _, err := s.db.ExecContext(ctx, updateQuery, dto.Login, dto.Password, id); err != nil {
		return fmt.Errorf("%w: %w", ErrUpdate, err)
	}
	return nil
}
