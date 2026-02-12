package sources

import (
	"context"
	"log"

	"go-scrapper/internal/models"
	"go-scrapper/internal/scraper"
)

type StubSource struct {
	Enabled bool
	Logger  *log.Logger
}

func (s *StubSource) Name() string {
	return "stub"
}

func (s *StubSource) Run(_ context.Context, _ scraper.Clients) ([]models.Item, error) {
	if !s.Enabled {
		return []models.Item{}, nil
	}

	if s.Logger != nil {
		s.Logger.Printf("stub source enabled: no-op")
	}

	return []models.Item{}, nil
}
