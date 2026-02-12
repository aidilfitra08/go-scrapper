package dedupe

import (
	"context"
	"time"

	redislib "github.com/redis/go-redis/v9"
)

type Service struct {
	client *redislib.Client
	ttl    time.Duration
}

func NewService(client *redislib.Client, ttl time.Duration) *Service {
	return &Service{client: client, ttl: ttl}
}

func (s *Service) BuildKey(source, hash string) string {
	return "dedupe:" + source + ":" + hash
}

func (s *Service) ShouldProcess(ctx context.Context, key string) (bool, error) {
	return s.client.SetNX(ctx, key, "1", s.ttl).Result()
}
