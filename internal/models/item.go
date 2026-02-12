package models

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"net/url"
	"strings"
	"time"
)

type Item struct {
	ID          int64     `json:"id"`
	Hash        string    `json:"hash"`
	Source      string    `json:"source"`
	URL         string    `json:"url"`
	Title       string    `json:"title"`
	Content     string    `json:"content"`
	PublishedAt time.Time `json:"published_at"`
	CreatedAt   time.Time `json:"created_at"`
}

func (i *Item) NormalizeAndValidate() error {
	i.Source = strings.TrimSpace(i.Source)
	i.URL = strings.TrimSpace(i.URL)
	i.Title = strings.TrimSpace(i.Title)
	i.Content = strings.TrimSpace(i.Content)

	if i.Source == "" {
		return errors.New("source is required")
	}

	if i.URL == "" {
		return errors.New("url is required")
	}

	if _, err := url.ParseRequestURI(i.URL); err != nil {
		return errors.New("invalid url")
	}

	if i.CreatedAt.IsZero() {
		i.CreatedAt = time.Now().UTC()
	}

	if i.Hash == "" {
		i.Hash = ComputeHash(i.Source, i.URL)
	}

	return nil
}

func ComputeHash(source, urlValue string) string {
	h := sha256.Sum256([]byte(source + "|" + urlValue))
	return hex.EncodeToString(h[:])
}
