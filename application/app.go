package application

import (
	"context"
	"fmt"
	"net/http"
	"time"

	"github.com/redis/go-redis/v9"
)

type App struct {
	router http.Handler
	rdb    *redis.Client
	cfg    Config
}

// app constructor
func New(config Config) *App {
	app := &App{}

	app.cfg = config
	app.rdb = redis.NewClient(&redis.Options{}) // by default, address is "localhost:6379", no password, db number is 0
	app.loadRoutes()

	return app
}

func (a *App) Start(ctx context.Context) error {
	server := &http.Server{
		Addr:    fmt.Sprintf(":%d", a.cfg.ServerPort),
		Handler: a.router, // *chi.Mux implements http.Handler
	}

	err := a.rdb.Ping(ctx).Err()
	if err != nil {
		return fmt.Errorf("error connecting to Redis: %w", err)
	}

	defer func() {
		if err = a.rdb.Close(); err != nil {
			fmt.Println("error closing Redis connection: ", err)
		}
	}()

	fmt.Println("Starting server on port", a.cfg.ServerPort)

	ch := make(chan error, 1)

	go func() {
		err = server.ListenAndServe()
		if err != nil {
			ch <- fmt.Errorf("error starting server: %w", err)
		}
		close(ch)
	}()

	go func() {
		ticker := time.NewTicker(2 * time.Second)
		defer ticker.Stop()

		for range ticker.C {
			if err := a.rdb.Ping(ctx).Err(); err != nil {
				ch <- fmt.Errorf("error pinging Redis: %w", err)
				close(ch)
			}
		}
	}()

	select {
	case err := <-ch:
		return err
	case <-ctx.Done():
		// ctx уже отменен, нужно использовать новый контекст для завершения сервера
		timeout, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()

		return server.Shutdown(timeout)
	}
}
