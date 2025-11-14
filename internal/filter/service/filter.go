package service

import (
	"context"
	"upwrk/internal/filter"
	"upwrk/internal/filter/entity"
	"upwrk/pkg/logger"
)

type FilterService struct {
	l  logger.Interface
	fr filter.FilterRepo
}

func NewFilterService(l logger.Interface, fr filter.FilterRepo) *FilterService {
	return &FilterService{l, fr}
}

func (s *FilterService) ListByFeedID(ctx context.Context, id string) ([]*entity.Filter, error) {
	return s.fr.ListByFeedID(ctx, id)
}

func (s *FilterService) GetByID(ctx context.Context, id string) (*entity.Filter, error) {
	u, err := s.fr.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	return u, err
}

func (s *FilterService) Create(ctx context.Context, w *entity.Filter) error {
	return s.fr.Create(ctx, w)
}

func (s *FilterService) Update(ctx context.Context, w *entity.Filter) error {
	return s.fr.Update(ctx, w)
}

func (s *FilterService) Delete(ctx context.Context, id string) error {
	return s.fr.Delete(ctx, id)
}
