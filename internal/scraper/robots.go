package scraper

import (
	"context"
	"net/http"
	"net/url"
	"sync"
	"time"

	"github.com/temoto/robotstxt"
)

type RobotsCache struct {
	mu        sync.Mutex
	userAgent string
	client    *http.Client
	rules     map[string]*robotstxt.Group
}

func NewRobotsCache(userAgent string, timeout time.Duration) *RobotsCache {
	return &RobotsCache{
		userAgent: userAgent,
		client: &http.Client{
			Timeout: timeout,
		},
		rules: make(map[string]*robotstxt.Group),
	}
}

func (r *RobotsCache) Allowed(ctx context.Context, rawURL string) (bool, error) {
	parsed, err := url.Parse(rawURL)
	if err != nil {
		return false, err
	}

	key := parsed.Scheme + "://" + parsed.Host

	r.mu.Lock()
	group, ok := r.rules[key]
	r.mu.Unlock()

	if !ok {
		group, err = r.fetchGroup(ctx, key, parsed.Host)
		if err != nil {
			return true, err
		}

		r.mu.Lock()
		r.rules[key] = group
		r.mu.Unlock()
	}

	return group.Test(parsed.Path), nil
}

func (r *RobotsCache) fetchGroup(ctx context.Context, baseURL, host string) (*robotstxt.Group, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, baseURL+"/robots.txt", nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", r.userAgent)

	resp, err := r.client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		data, err := robotstxt.FromResponse(resp)
		if err != nil {
			return nil, err
		}
		return data.FindGroup(r.userAgent), nil
	}

	data, err := robotstxt.FromResponse(resp)
	if err != nil {
		return nil, err
	}

	return data.FindGroup(r.userAgent), nil
}
