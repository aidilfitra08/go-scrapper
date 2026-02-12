package scheduler

import (
	"context"
	"log"
	"time"

	"go-scrapper/internal/scraper"
)

type Scheduler struct {
	Interval time.Duration
	Runner   *scraper.Runner
	Clients  scraper.Clients
	Logger   *log.Logger
}

func (s *Scheduler) Start(ctx context.Context) {
	if s.Logger == nil {
		s.Logger = log.Default()
	}

	s.run(ctx)

	ticker := time.NewTicker(s.Interval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			s.Logger.Printf("scheduler stopped")
			return
		case <-ticker.C:
			s.run(ctx)
		}
	}
}

func (s *Scheduler) run(ctx context.Context) {
	s.Logger.Printf("scrape run started")
	s.Runner.RunOnce(ctx, s.Clients)
	s.Logger.Printf("scrape run completed")
}
