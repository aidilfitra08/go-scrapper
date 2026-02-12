package scraper

import (
	"context"

	"go-scrapper/internal/models"
)

type Source interface {
	Name() string
	Run(ctx context.Context, clients Clients) ([]models.Item, error)
}

type Clients struct {
	Static  StaticFetcher
	Dynamic DynamicFetcher
}

type StaticFetcher interface {
	Fetch(ctx context.Context, url string) ([]byte, error)
}

type DynamicFetcher interface {
	Fetch(ctx context.Context, url string) (string, error)
}
