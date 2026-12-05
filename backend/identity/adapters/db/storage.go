package db

import (
	"context"
	"embed"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"musicshop/identity/core"
	"musicshop/internal/platform/fault"
	"musicshop/internal/platform/storage"
)

//go:embed migrations/*.sql
var migrations embed.FS

type Store struct{ pool *pgxpool.Pool }

func New(ctx context.Context, url string) (*Store, error) {
	p, err := storage.Open(ctx, url, migrations)
	return &Store{pool: p}, err
}
func (s *Store) Close() { s.pool.Close() }
func scan(row pgx.Row) (core.User, error) {
	var u core.User
	err := row.Scan(&u.ID, &u.Email, &u.Name, &u.Role, &u.PasswordHash)
	if errors.Is(err, pgx.ErrNoRows) {
		return u, fault.New("not_found", "user not found")
	}
	return u, err
}
func (s *Store) CreateUser(ctx context.Context, u core.User) (core.User, error) {
	_, err := s.pool.Exec(ctx, `INSERT INTO users(id,email,name,role,password_hash) VALUES($1,$2,$3,$4,$5)`, u.ID, u.Email, u.Name, u.Role, u.PasswordHash)
	var pg *pgconn.PgError
	if errors.As(err, &pg) && pg.Code == "23505" {
		return core.User{}, fault.New("conflict", "email is already registered")
	}
	u.PasswordHash = nil
	return u, err
}
func (s *Store) FindUser(ctx context.Context, email string) (core.User, error) {
	return scan(s.pool.QueryRow(ctx, `SELECT id::text,email,name,role,password_hash FROM users WHERE email=$1`, email))
}
func (s *Store) EnsureEmployee(ctx context.Context, u core.User) error {
	_, err := s.pool.Exec(ctx, `INSERT INTO users(id,email,name,role,password_hash) VALUES($1,$2,$3,'employee',$4) ON CONFLICT(email) DO NOTHING`, u.ID, u.Email, u.Name, u.PasswordHash)
	if err != nil {
		return err
	}
	existing, err := s.FindUser(ctx, u.Email)
	if err != nil {
		return err
	}
	if existing.Role != "employee" {
		return fault.New("conflict", "bootstrap email belongs to a customer; choose a different employee email")
	}
	return nil
}
func (s *Store) CreateSession(ctx context.Context, user, hash string, expires time.Time) error {
	_, err := s.pool.Exec(ctx, `INSERT INTO sessions(token_hash,user_id,expires_at) VALUES($1,$2,$3)`, hash, user, expires)
	return err
}
func (s *Store) SessionUser(ctx context.Context, hash string) (core.User, error) {
	u, err := scan(s.pool.QueryRow(ctx, `SELECT u.id::text,u.email,u.name,u.role,u.password_hash FROM sessions s JOIN users u ON u.id=s.user_id WHERE s.token_hash=$1 AND s.expires_at>now()`, hash))
	if fault.Code(err) == "not_found" {
		return core.User{}, fault.New("unauthenticated", "invalid or expired session")
	}
	u.PasswordHash = nil
	return u, err
}
func (s *Store) DeleteSession(ctx context.Context, hash string) error {
	_, err := s.pool.Exec(ctx, `DELETE FROM sessions WHERE token_hash=$1`, hash)
	return err
}
