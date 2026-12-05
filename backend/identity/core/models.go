package core

import "time"

type User struct {
	ID, Email, Name, Role string
	PasswordHash          []byte
}
type Session struct {
	User      User
	Token     string
	ExpiresAt time.Time
}
