package job

import (
	"context"
	filterEntity "upwrk/internal/filter/entity"
	jobEntity "upwrk/internal/job/entity"
)

type (
	JobRepo interface {
		Create(ctx context.Context, j *jobEntity.Job) error
		Update(ctx context.Context, j *jobEntity.Job) error
		List(ctx context.Context) ([]*jobEntity.Job, error)
		ListByFilter(ctx context.Context, filter filterEntity.Filter) ([]*jobEntity.Job, error)
		ListByFeedID(ctx context.Context, feedID string) ([]*jobEntity.Job, error)
		GetByID(ctx context.Context, id string) (*jobEntity.Job, error)
		DeleteOld(day int) error
		GetByGUID(ctx context.Context, GUID string) (*jobEntity.Job, error)
		GetByGUIDAndFeedID(ctx context.Context, GUID string, feedID string) (*jobEntity.Job, error)
	}
)
