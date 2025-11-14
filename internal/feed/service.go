package feed

import (
	"context"
	"upwrk/internal/feed/entity"
)

type (
	FeedService interface {
		Create(ctx context.Context, w *entity.Feed) error
		Update(ctx context.Context, w *entity.Feed) error
		Delete(ctx context.Context, id string) error
		ListByUserID(ctx context.Context, uid string) ([]*entity.Feed, error)
		GetByID(ctx context.Context, id string) (*entity.Feed, error)
	}
)
