package main

import (
	"context"
	"errors"
	"io"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"
)

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		io.WriteString(w, "{\"status\":\"ok\"}\n")
	})

	pgHost, redisAddr := os.Getenv("PGHOST"), os.Getenv("REDIS_ADDR")
	if pgHost != "" || redisAddr != "" {
		if pgHost == "" || redisAddr == "" {
			return errors.New("PGHOST and REDIS_ADDR must be configured together")
		}

		db, err := pgxpool.New(context.Background(), "")
		if err != nil {
			return err
		}
		defer db.Close()

		cache := redis.NewClient(&redis.Options{
			Addr:                  redisAddr,
			ContextTimeoutEnabled: true,
		})
		defer cache.Close()

		mux.HandleFunc("GET /ready", func(w http.ResponseWriter, r *http.Request) {
			ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
			defer cancel()

			if err := db.Ping(ctx); err != nil {
				http.Error(w, "PostgreSQL unavailable", http.StatusServiceUnavailable)
				return
			}
			if err := cache.Ping(ctx).Err(); err != nil {
				http.Error(w, "Redis unavailable", http.StatusServiceUnavailable)
				return
			}

			w.Header().Set("Content-Type", "application/json")
			io.WriteString(w, "{\"postgres\":\"ok\",\"redis\":\"ok\"}\n")
		})
	}

	server := &http.Server{
		Addr:              ":8080",
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
	}

	log.Printf("Listening on %s", server.Addr)
	return server.ListenAndServe()
}
