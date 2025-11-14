package service

import (
	"context"
	"fmt"
	"strconv"
	"strings"
	"time"
	filterEntity "upwrk/internal/filter/entity"
	"upwrk/internal/job"
	jobEntity "upwrk/internal/job/entity"
	"upwrk/pkg/logger"
)

type JobService struct {
	l  logger.Interface
	jr job.JobRepo
}

func NewJobService(l logger.Interface, jr job.JobRepo) *JobService {
	return &JobService{l, jr}
}

func (s *JobService) Create(ctx context.Context, job *jobEntity.Job) error {
	return s.jr.Create(ctx, job)
}

func (s *JobService) ListByFilter(ctx context.Context, filter filterEntity.Filter) ([]*jobEntity.Job, error) {
	return s.jr.ListByFilter(ctx, filter)
}

func (s *JobService) ListByFeedID(ctx context.Context, feedID string) ([]*jobEntity.Job, error) {
	return s.jr.ListByFeedID(ctx, feedID)
}

func (s *JobService) GetByID(ctx context.Context, id string) (*jobEntity.Job, error) {
	j, err := s.jr.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	return j, err
}

func (s *JobService) GetByGUID(ctx context.Context, GUID string) (*jobEntity.Job, error) {
	j, err := s.jr.GetByGUID(ctx, GUID)
	if err != nil {
		return nil, err
	}

	return j, err
}

func (s *JobService) GetByGUIDAndFeedID(ctx context.Context, GUID string, FeedID string) (*jobEntity.Job, error) {
	j, err := s.jr.GetByGUIDAndFeedID(ctx, GUID, FeedID)
	if err != nil {
		return nil, err
	}

	return j, err
}

func (s *JobService) Update(ctx context.Context, job *jobEntity.Job) error {
	return s.jr.Update(ctx, job)
}

func (s *JobService) RebuildTime(ctx context.Context) error {
	jobs, err := s.jr.List(ctx)
	if err != nil {
		return err
	}

	layout := "Mon, 02 Jan 2006 15:04:05"

	for _, j := range jobs {
		dateString := strings.Replace(j.Published, " +0000", "", -1)

		parsedTime, err := time.Parse(layout, dateString)
		if err != nil {
			fmt.Println("Error parsing date:", err)
			return err
		}

		j.Published = strconv.FormatInt(parsedTime.Unix(), 10)

		err = s.jr.Update(ctx, j)
		if err != nil {
			return err
		}
	}

	return nil
}
