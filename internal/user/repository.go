package user

import (
	"context"
	"upwrk/internal/user/entity"
)

type UserRepository interface {
	Create(ctx context.Context, u *entity.User) error
	Delete(ctx context.Context, id string) error
	Update(ctx context.Context, u *entity.User) error
	List(ctx context.Context) ([]*entity.User, error)
	GetByID(ctx context.Context, id string) (*entity.User, error)
	GetByUsername(ctx context.Context, username string) (*entity.User, error)
}
