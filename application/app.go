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
}

func New() *App {
	app := &App{
		router: loadRoutes(),
		rdb:    redis.NewClient(&redis.Options{}), // by default, address is "localhost:6379", no password, db number is 0
	}

	return app
}

func (a *App) Start(ctx context.Context) error {
	server := &http.Server{
		Addr:    ":3000",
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

	fmt.Println("Starting server on :3000")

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
