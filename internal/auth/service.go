package auth

import (
	"context"
)

type AuthService interface {
	Register(ctx context.Context, username, password string) error
	Login(ctx context.Context, username, password string) (string, string, error)
	HashPassword(password string) (string, error)
	CheckPassword(hashedPassword, password string) error
}
