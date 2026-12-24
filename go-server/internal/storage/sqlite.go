package storage

import (
	"context"
	"database/sql"

	"user-api/internal/models"

	_ "modernc.org/sqlite"
)

// UserRepository describes the persistence operations used by HTTP handlers.
type UserRepository interface {
	CreateUser(ctx context.Context, name string) (*models.User, error)
	FindUser(ctx context.Context, id int64) (*models.User, error)
}

// SQLite stores users in a SQLite database.
type SQLite struct {
	db *sql.DB
}

// NewSQLite opens a SQLite database at path.
func NewSQLite(path string) (*SQLite, error) {
	db, err := sql.Open("sqlite", path)
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(1)
	return &SQLite{db: db}, nil
}

// Init creates the user table when it does not already exist.
func (s *SQLite) Init(ctx context.Context) error {
	if err := s.db.PingContext(ctx); err != nil {
		return err
	}
	_, err := s.db.ExecContext(ctx, `
		CREATE TABLE IF NOT EXISTS users (
			id INTEGER PRIMARY KEY,
			name TEXT NOT NULL
		)
	`)
	return err
}

// CreateUser inserts a user and returns the persisted record.
func (s *SQLite) CreateUser(ctx context.Context, name string) (*models.User, error) {
	result, err := s.db.ExecContext(ctx, "INSERT INTO users (name) VALUES (?)", name)
	if err != nil {
		return nil, err
	}
	id, err := result.LastInsertId()
	if err != nil {
		return nil, err
	}
	return &models.User{ID: id, Name: name}, nil
}

// FindUser looks up a user by ID. It returns sql.ErrNoRows when absent.
func (s *SQLite) FindUser(ctx context.Context, id int64) (*models.User, error) {
	user := &models.User{}
	err := s.db.QueryRowContext(
		ctx,
		"SELECT id, name FROM users WHERE id = ?",
		id,
	).Scan(&user.ID, &user.Name)
	if err != nil {
		return nil, err
	}
	return user, nil
}

// Close releases the database connection pool.
func (s *SQLite) Close() error {
	return s.db.Close()
}
