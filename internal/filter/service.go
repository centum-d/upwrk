package filter

import (
	"context"
	"upwrk/internal/filter/entity"
)

type (
	FilterService interface {
		Create(ctx context.Context, f *entity.Filter) error
		Update(ctx context.Context, f *entity.Filter) error
		Delete(ctx context.Context, id string) error
		ListByFeedID(ctx context.Context, id string) ([]*entity.Filter, error)
		GetByID(ctx context.Context, id string) (*entity.Filter, error)
	}
)
