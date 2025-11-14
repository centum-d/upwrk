package job

import (
	"context"
	filterEntity "upwrk/internal/filter/entity"
	jobEntity "upwrk/internal/job/entity"
)

type (
	JobService interface {
		Create(ctx context.Context, j *jobEntity.Job) error
		ListByFilter(ctx context.Context, f filterEntity.Filter) ([]*jobEntity.Job, error)
		ListByFeedID(ctx context.Context, feedID string) ([]*jobEntity.Job, error)
	}
)
