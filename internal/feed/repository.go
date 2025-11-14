package feed

import (
	"context"
	"upwrk/internal/feed/entity"
)

type (
	FeedRepo interface {
		Create(ctx context.Context, f *entity.Feed) error
		Update(ctx context.Context, f *entity.Feed) error
		Delete(ctx context.Context, id string) error
		List(ctx context.Context) ([]*entity.Feed, error)
		ListByUserID(ctx context.Context, id string) ([]*entity.Feed, error)
		GetByID(ctx context.Context, id string) (*entity.Feed, error)
	}
)
