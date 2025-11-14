package service

import (
	"context"
	"github.com/mmcdole/gofeed"
	"github.com/robfig/cron/v3"
	"strconv"
	"strings"
	"time"
	"upwrk/internal/feed"
	"upwrk/internal/feed/entity"
	"upwrk/internal/job"
	je "upwrk/internal/job/entity"
	"upwrk/internal/opti"
	"upwrk/pkg/logger"
)

type SchedulerService struct {
	l  logger.Interface
	fr feed.FeedRepo
	jr job.JobRepo
	or opti.OptiRepo
}

func NewSchedulerService(l logger.Interface, fr feed.FeedRepo, jr job.JobRepo, or opti.OptiRepo) *SchedulerService {
	return &SchedulerService{l, fr, jr, or}
}

func (s *SchedulerService) Run() error {
	c := cron.New()

	s.l.Info("Start schedule")

	fp := gofeed.NewParser()

	c.AddFunc("0/1 * * * *", func() {
		s.l.Info("Tick for feeds")

		ctx := context.TODO()

		fds, err := s.fr.List(ctx)
		if err != nil {
			s.l.Error(err)
		}

		if len(fds) > 0 {
			for _, f := range fds {
				s.getJobs(ctx, fp, f)
			}
		}
	})

	c.AddFunc("0 * * * *", func() {
		s.l.Info("Tick for delete old jobs")

		err := s.jr.DeleteOld(3)
		if err != nil {
			s.l.Error(err)
		} else {
			s.l.Info("Old jobs was deleted")
		}

		err = s.or.Vacuum()
		if err != nil {
			s.l.Error(err)
		} else {
			s.l.Info("Optimize was done")
		}
	})

	c.Start()

	return nil
}

func (s *SchedulerService) getJobs(ctx context.Context, fp *gofeed.Parser, f *entity.Feed) {
	s.l.Info("Start add new jobs to feed: " + f.ID)

	data, err := fp.ParseURL(f.Path)

	if err != nil {
		s.l.Error(err)
		return
	}

	if len(data.Items) > 0 {
		for _, item := range data.Items {
			model, _ := s.jr.GetByGUIDAndFeedID(ctx, item.GUID, f.ID)

			if model != nil {
				s.l.Info("Skip job: ", model.Title)
				continue
			}

			var j je.Job

			j.FeedID = f.ID
			j.GUID = item.GUID
			j.Title = item.Title
			j.Link = item.Link
			j.Description = item.Description
			j.Read = false

			layout := "Mon, 02 Jan 2006 15:04:05"

			dateString := strings.Replace(item.Published, " +0000", "", -1)

			parsedTime, err := time.Parse(layout, dateString)
			if err != nil {
				s.l.Error("Error parsing date:", err)
			}

			j.Published = strconv.FormatInt(parsedTime.Unix(), 10)

			err = s.jr.Create(ctx, &j)
			if err != nil {
				s.l.Error(err)
			}

			s.l.Info("New job was added: ", j.Title)
		}

		s.l.Info("Jobs was added to feed: " + f.ID)
	}
}
