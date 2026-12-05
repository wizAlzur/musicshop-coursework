package core

import (
	"context"
	"net/mail"
	"strings"
	"time"
	"unicode/utf8"

	"musicshop/internal/platform/fault"
	"musicshop/internal/platform/value"
)

type Service struct {
	store     Store
	passwords Passwords
	ttl       time.Duration
}

func NewService(store Store, passwords Passwords, ttl time.Duration) *Service {
	return &Service{store: store, passwords: passwords, ttl: ttl}
}
func email(s string) (string, error) {
	s = strings.ToLower(strings.TrimSpace(s))
	a, err := mail.ParseAddress(s)
	if err != nil || a.Address != s || len(s) > 254 {
		return "", fault.New("invalid_argument", "valid email is required")
	}
	return s, nil
}
func (s *Service) newUser(address, password, name, role string) (User, error) {
	address, err := email(address)
	if err != nil {
		return User{}, err
	}
	name = strings.TrimSpace(name)
	if utf8.RuneCountInString(name) < 1 || utf8.RuneCountInString(name) > 100 {
		return User{}, fault.New("invalid_argument", "name must contain 1 to 100 characters")
	}
	if len(password) < 12 || len(password) > 72 {
		return User{}, fault.New("invalid_argument", "password must contain 12 to 72 bytes")
	}
	hash, err := s.passwords.Hash(password)
	if err != nil {
		return User{}, err
	}
	return User{ID: value.ID(), Email: address, Name: name, Role: role, PasswordHash: hash}, nil
}
func (s *Service) Register(ctx context.Context, address, password, name string) (User, error) {
	u, err := s.newUser(address, password, name, "customer")
	if err != nil {
		return User{}, err
	}
	return s.store.CreateUser(ctx, u)
}
func (s *Service) BootstrapEmployee(ctx context.Context, address, password string) error {
	u, err := s.newUser(address, password, "Store employee", "employee")
	if err != nil {
		return err
	}
	return s.store.EnsureEmployee(ctx, u)
}
func (s *Service) Login(ctx context.Context, address, password string) (Session, error) {
	address, err := email(address)
	if err != nil {
		return Session{}, fault.New("unauthenticated", "invalid email or password")
	}
	u, err := s.store.FindUser(ctx, address)
	if err != nil && fault.Code(err) != "not_found" {
		return Session{}, err
	}
	if !s.passwords.Verify(u.PasswordHash, password) || err != nil {
		return Session{}, fault.New("unauthenticated", "invalid email or password")
	}
	token := value.Token()
	expires := time.Now().UTC().Add(s.ttl)
	if err = s.store.CreateSession(ctx, u.ID, value.Hash(token), expires); err != nil {
		return Session{}, err
	}
	u.PasswordHash = nil
	return Session{User: u, Token: token, ExpiresAt: expires}, nil
}
func (s *Service) Authenticate(ctx context.Context, token string) (User, error) {
	if len(token) != 64 {
		return User{}, fault.New("unauthenticated", "invalid or expired session")
	}
	return s.store.SessionUser(ctx, value.Hash(token))
}
func (s *Service) Logout(ctx context.Context, token string) error {
	if len(token) != 64 {
		return fault.New("unauthenticated", "invalid session")
	}
	return s.store.DeleteSession(ctx, value.Hash(token))
}
