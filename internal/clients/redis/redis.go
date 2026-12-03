package redis

import (
	"context"
	"fmt"

	go_redis "github.com/redis/go-redis/v9"
)

func NewRedisConn(ctx context.Context, host, port, password string) (*go_redis.Client, error) {
	c := go_redis.NewClient(&go_redis.Options{
		Addr:     fmt.Sprintf("%s:%s", host, port),
		Password: password,
		DB:       0,
	})

	if err := c.Ping(ctx).Err(); err != nil {
		return nil, err
	}

	return c, nil
}
