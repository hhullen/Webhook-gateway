package main

import (
	"context"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"webhook-gateway/internal/api/v1"
	authservice "webhook-gateway/internal/clients/auth_service"
	"webhook-gateway/internal/clients/redis"
	"webhook-gateway/internal/service"

	gracefulshutdowner "github.com/hhullen/go-goods/graceful_shutdowner"
	"github.com/hhullen/go-goods/logger"
	redislimiter "github.com/hhullen/go-goods/redis_limiter"
)

const (
	address = ":8080"
)

func main() {
	ctx, cancelCtx := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer cancelCtx()

	logAPI := logger.NewLogger(os.Stdout, "API ")
	logGWService := logger.NewLogger(os.Stdout, "GATEWAY SERVICE ")

	graceShut := gracefulshutdowner.NewShutdowner()
	go func() {
		<-ctx.Done()
		ctx, cancelF := context.WithTimeout(context.Background(), time.Second*10)
		defer cancelF()
		err := graceShut.Stop(ctx)
		if err != nil {
			logGWService.ErrorKV("error while graceful shutdown", "error", err)
			os.Exit(1)
		}
	}()

	authService := authservice.NewClient()
	graceShut.Add(func(_ context.Context) error {
		return authService.Close()
	})

	gwService := service.NewService(logGWService)
	graceShut.Add(func(ctx context.Context) error {
		gwService.Stop(ctx)
		return nil
	})

	// TODO
	// Getting secrets from some service. No hardcode!
	redisHost := "redis_service"
	redisPort := "6379"
	redisPassword := "default"

	redisClient, err := redis.NewRedisConn(ctx, redisHost, redisPort, redisPassword)
	if err != nil {
		logGWService.FatalKV("failed getting Redis client", "error", err)
		os.Exit(1)
	}
	graceShut.Add(func(ctx context.Context) error {
		return redisClient.Close()
	})

	lim := redislimiter.NewRedisRateLimiter(redisClient)

	apiObj, err := api.NewAPI(address, gwService, authService, lim, logAPI)
	if err != nil {
		logAPI.Fatal(err)
	}

	graceShut.Add(func(ctx context.Context) error {
		return apiObj.Stop(ctx)
	})

	if err := apiObj.StartListening(); err != nil && err != http.ErrServerClosed {
		logGWService.ErrorKV("listening error", "error", err)
	}
}
