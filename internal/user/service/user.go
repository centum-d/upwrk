package service

import (
	"context"
	"upwrk/internal/user"
	"upwrk/internal/user/entity"
	"upwrk/pkg/logger"
)

type UserService struct {
	l  logger.Interface
	ur user.UserRepository
}

func NewUserService(l logger.Interface, ur user.UserRepository) *UserService {
	return &UserService{l, ur}
}

func (s *UserService) Create(ctx context.Context, u *entity.User) error {
	return s.ur.Create(ctx, u)
}

func (s *UserService) Update(ctx context.Context, u *entity.User) error {
	return s.ur.Update(ctx, u)
}

func (s *UserService) Delete(ctx context.Context, id string) error {
	return s.ur.Delete(ctx, id)
}

func (s *UserService) List(ctx context.Context) ([]*entity.User, error) {
	return s.ur.List(ctx)
}

func (s *UserService) GetByID(ctx context.Context, id string) (*entity.User, error) {
	u, err := s.ur.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	return u, err
}

func (s *UserService) GetByUsername(ctx context.Context, username string) (*entity.User, error) {
	u, err := s.ur.GetByUsername(ctx, username)
	if err != nil {
		return nil, err
	}

	return u, err
}
