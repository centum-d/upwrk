package main

import (
	"context"
	"fmt"
	"github.com/urfave/cli/v2"
	"log"
	"os"
	"upwrk/internal/config"
	jobRepo "upwrk/internal/job/repository/sqlite"
	jobService "upwrk/internal/job/service"
	"upwrk/pkg/logger"
	"upwrk/pkg/sqlite"
)

func main() {
	l := logger.New("info")

	// Configuration
	cfg, err := config.NewConfig()
	if err != nil {
		log.Fatalf("Config error: %s", err)
	}

	// Repository
	d, err := sqlite.New(cfg.SQLite.URL)
	if err != nil {
		l.Fatal(fmt.Errorf("app - Run - sqlite.New: %w", err))
	}

	app := &cli.App{
		Commands: []*cli.Command{
			{
				Name:    "rebuild-jobs-time",
				Aliases: []string{"a"},
				Usage:   "Rebuild jobs time",
				Action: func(cCtx *cli.Context) error {
					// Initialize repositories
					jRepo := jobRepo.NewJobRepo(d)

					// Initialize services3
					jService := jobService.NewJobService(l, jRepo)

					err := jService.RebuildTime(context.Background())
					if err != nil {
						return err
					}

					return nil
				},
			},
		},
	}

	if err := app.Run(os.Args); err != nil {
		log.Fatal(err)
	}
}
