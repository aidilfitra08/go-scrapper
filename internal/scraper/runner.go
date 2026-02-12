package scraper

import (
	"context"
	"log"

	"go-scrapper/internal/dedupe"
	"go-scrapper/internal/models"
	"go-scrapper/internal/storage"
)

type Runner struct {
	Sources []Source
	Store   *storage.ItemStore
	Dedupe  *dedupe.Service
	Logger  *log.Logger
}

func (r *Runner) RunOnce(ctx context.Context, clients Clients) {
	if r.Logger == nil {
		r.Logger = log.Default()
	}

	for _, source := range r.Sources {
		items, err := source.Run(ctx, clients)
		if err != nil {
			r.Logger.Printf("source %s failed: %v", source.Name(), err)
			continue
		}

		for _, item := range items {
			if err := item.NormalizeAndValidate(); err != nil {
				r.Logger.Printf("invalid item from %s: %v", source.Name(), err)
				continue
			}

			if r.Dedupe != nil {
				key := r.Dedupe.BuildKey(item.Source, item.Hash)
				allowed, err := r.Dedupe.ShouldProcess(ctx, key)
				if err != nil {
					r.Logger.Printf("dedupe error for %s: %v", item.URL, err)
				}
				if !allowed {
					continue
				}
			}

			if err := r.Store.InsertItem(ctx, item); err != nil {
				r.Logger.Printf("store error for %s: %v", item.URL, err)
			}
		}
	}
}

func NormalizeItems(items []models.Item) []models.Item {
	normalized := make([]models.Item, 0, len(items))
	for _, item := range items {
		if err := item.NormalizeAndValidate(); err == nil {
			normalized = append(normalized, item)
		}
	}
	return normalized
}
