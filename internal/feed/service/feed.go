package service

import (
	"context"
	"upwrk/internal/feed"
	fde "upwrk/internal/feed/entity"
	"upwrk/pkg/logger"
)

type FeedService struct {
	l  logger.Interface
	fr feed.FeedRepo
}

func NewFeedService(l logger.Interface, fr feed.FeedRepo) *FeedService {
	return &FeedService{l, fr}
}

func (s *FeedService) ListByUserID(ctx context.Context, id string) ([]*fde.Feed, error) {
	return s.fr.ListByUserID(ctx, id)
}

func (s *FeedService) GetByID(ctx context.Context, id string) (*fde.Feed, error) {
	u, err := s.fr.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	return u, err
}

func (s *FeedService) Create(ctx context.Context, f *fde.Feed) error {
	return s.fr.Create(ctx, f)
}

func (s *FeedService) Update(ctx context.Context, f *fde.Feed) error {
	return s.fr.Update(ctx, f)
}

func (s *FeedService) Delete(ctx context.Context, id string) error {
	return s.fr.Delete(ctx, id)
}
