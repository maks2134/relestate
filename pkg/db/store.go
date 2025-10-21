package db

import (
	"database/sql"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"
)

var ErrNotFound = errors.New("not found")

type User struct {
	ID           string    `db:"id" json:"id"`
	Email        string    `db:"email" json:"email"`
	PasswordHash string    `db:"password_hash"`
	Name         string    `db:"name" json:"name"`
	Role         string    `db:"role" json:"role"`
	CreatedAt    time.Time `db:"created_at" json:"created_at"`
	UpdatedAt    time.Time `db:"updated_at" json:"updated_at"`
}

type RefreshToken struct {
	ID        string    `db:"id" json:"id"`
	UserID    string    `db:"user_id" json:"user_id"`
	Token     string    `db:"token" json:"token"`
	ExpiresAt time.Time `db:"expires_at" json:"expires_at"`
	CreatedAt time.Time `db:"created_at" json:"created_at"`
}

type Store interface {
	CreateUser(u *User) error
	GetUserByEmail(email string) (*User, error)
	GetUserByID(id string) (*User, error)
	SaveRefreshToken(t *RefreshToken) error
	GetRefreshToken(token string) (*RefreshToken, error)
	DeleteRefreshToken(token string) error
	Close() error
}

type sqlxStore struct {
	db *sqlx.DB
}

func NewSQLX(db *sqlx.DB) Store {
	return &sqlxStore{db: db}
}

func (s *sqlxStore) Close() error {
	return s.db.Close()
}

func (s *sqlxStore) CreateUser(u *User) error {
	if u.ID == "" {
		u.ID = uuid.NewString()
	}
	now := time.Now().UTC()
	u.CreatedAt = now
	u.UpdatedAt = now

	query := `
	INSERT INTO users (id, email, password_hash, name, role, created_at, updated_at)
	VALUES (:id, :email, :password_hash, :name, :role, :created_at, :updated_at)
	`
	_, err := s.db.NamedExec(query, u)
	return err
}

func (s *sqlxStore) GetUserByEmail(email string) (*User, error) {
	q := `SELECT id, email, password_hash, name, role, created_at, updated_at FROM users WHERE email = $1 LIMIT 1`
	var u User
	if err := s.db.Get(&u, q, email); err != nil {
		if err == sql.ErrNoRows {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return &u, nil
}

func (s *sqlxStore) GetUserByID(id string) (*User, error) {
	q := `SELECT id, email, password_hash, name, role, created_at, updated_at FROM users WHERE id = $1 LIMIT 1`
	var u User
	if err := s.db.Get(&u, q, id); err != nil {
		if err == sql.ErrNoRows {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return &u, nil
}

func (s *sqlxStore) SaveRefreshToken(t *RefreshToken) error {
	if t.ID == "" {
		t.ID = uuid.NewString()
	}
	if t.CreatedAt.IsZero() {
		t.CreatedAt = time.Now().UTC()
	}
	q := `
	INSERT INTO refresh_tokens (id, user_id, token, expires_at, created_at)
	VALUES (:id, :user_id, :token, :expires_at, :created_at)
	`
	_, err := s.db.NamedExec(q, t)
	return err
}

func (s *sqlxStore) GetRefreshToken(token string) (*RefreshToken, error) {
	q := `SELECT id, user_id, token, expires_at, created_at FROM refresh_tokens WHERE token = $1 LIMIT 1`
	var t RefreshToken
	if err := s.db.Get(&t, q, token); err != nil {
		if err == sql.ErrNoRows {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return &t, nil
}

func (s *sqlxStore) DeleteRefreshToken(token string) error {
	q := `DELETE FROM refresh_tokens WHERE token = $1`
	res, err := s.db.Exec(q, token)
	if err != nil {
		return err
	}
	affected, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if affected == 0 {
		return ErrNotFound
	}
	return nil
}
