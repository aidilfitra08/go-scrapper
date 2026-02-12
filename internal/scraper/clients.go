package scraper

import (
	"context"
	"errors"
	"time"

	"go-scrapper/internal/config"

	"github.com/chromedp/chromedp"
	"github.com/gocolly/colly/v2"
)

type CollyFetcher struct {
	collector *colly.Collector
	robots    *RobotsCache
}

func NewCollyFetcher(cfg config.Config, robots *RobotsCache) *CollyFetcher {
	collector := colly.NewCollector(
		colly.UserAgent(cfg.UserAgent),
		colly.AllowURLRevisit(),
	)

	_ = collector.Limit(&colly.LimitRule{
		DomainGlob:  "*",
		Parallelism: 1,
		Delay:       2 * time.Second,
		RandomDelay: 1 * time.Second,
	})

	collector.SetRequestTimeout(cfg.RequestTimeout)

	return &CollyFetcher{
		collector: collector,
		robots:    robots,
	}
}

func (c *CollyFetcher) Fetch(ctx context.Context, url string) ([]byte, error) {
	if c.robots != nil {
		allowed, err := c.robots.Allowed(ctx, url)
		if err != nil {
			return nil, err
		}
		if !allowed {
			return nil, errors.New("disallowed by robots.txt")
		}
	}

	clone := c.collector.Clone()
	var body []byte
	var respErr error

	clone.OnResponse(func(r *colly.Response) {
		body = append([]byte(nil), r.Body...)
	})

	clone.OnError(func(_ *colly.Response, err error) {
		respErr = err
	})

	if err := clone.Visit(url); err != nil {
		return nil, err
	}

	if respErr != nil {
		return nil, respErr
	}

	if body == nil {
		return nil, errors.New("empty response body")
	}

	return body, nil
}

type ChromeFetcher struct {
	timeout time.Duration
	robots  *RobotsCache
}

func NewChromeFetcher(cfg config.Config, robots *RobotsCache) *ChromeFetcher {
	return &ChromeFetcher{
		timeout: cfg.RequestTimeout,
		robots:  robots,
	}
}

func (c *ChromeFetcher) Fetch(ctx context.Context, url string) (string, error) {
	if c.robots != nil {
		allowed, err := c.robots.Allowed(ctx, url)
		if err != nil {
			return "", err
		}
		if !allowed {
			return "", errors.New("disallowed by robots.txt")
		}
	}

	ctx, cancel := context.WithTimeout(ctx, c.timeout)
	defer cancel()

	allocatorCtx, cancelAllocator := chromedp.NewExecAllocator(
		ctx,
		append(chromedp.DefaultExecAllocatorOptions[:],
			chromedp.Headless,
			chromedp.DisableGPU,
		)...,
	)
	defer cancelAllocator()

	chromeCtx, cancelChrome := chromedp.NewContext(allocatorCtx)
	defer cancelChrome()

	var html string
	if err := chromedp.Run(
		chromeCtx,
		chromedp.Navigate(url),
		chromedp.OuterHTML("html", &html, chromedp.ByQuery),
	); err != nil {
		return "", err
	}

	return html, nil
}
