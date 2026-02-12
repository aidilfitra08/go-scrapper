package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"

	"go-scrapper/internal/config"
	"go-scrapper/internal/db"
	"go-scrapper/internal/dedupe"
	"go-scrapper/internal/redis"
	"go-scrapper/internal/scheduler"
	"go-scrapper/internal/scraper"
	"go-scrapper/internal/scraper/sources"
	"go-scrapper/internal/storage"
)

func main() {
	cfg := config.Load()

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	pool, err := db.NewPool(ctx, cfg.DBDSN)
	if err != nil {
		log.Fatalf("db init failed: %v", err)
	}
	defer pool.Close()

	redisClient, err := redis.NewClient(ctx, redis.ClientConfig{
		Addr:     cfg.RedisAddr,
		Password: cfg.RedisPassword,
		DB:       cfg.RedisDB,
	})
	if err != nil {
		log.Fatalf("redis init failed: %v", err)
	}
	defer func() { _ = redisClient.Close() }()

	store := storage.NewItemStore(pool)
	deduper := dedupe.NewService(redisClient, cfg.DedupeTTL)

	robots := scraper.NewRobotsCache(cfg.UserAgent, cfg.RequestTimeout)
	staticFetcher := scraper.NewCollyFetcher(cfg, robots)
	dynamicFetcher := scraper.NewChromeFetcher(cfg, robots)

	logger := log.Default()
	runner := &scraper.Runner{
		Sources: []scraper.Source{
			&sources.StubSource{Enabled: cfg.EnableStubSource, Logger: logger},
		},
		Store:  store,
		Dedupe: deduper,
		Logger: logger,
	}

	sched := &scheduler.Scheduler{
		Interval: cfg.ScrapeInterval,
		Runner:   runner,
		Clients:  scraper.Clients{Static: staticFetcher, Dynamic: dynamicFetcher},
		Logger:   logger,
	}

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)

	go func() {
		<-stop
		cancel()
	}()

	sched.Start(ctx)
}
