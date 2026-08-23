package main

import (
	"context"
	"fmt"
	"github.com/jackc/pgx/v5/pgxpool"
	"os"
	"path/filepath"
	"sort"
	"time"
)

func main() {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	url := os.Getenv("DATABASE_URL")
	if url == "" {
		url = "postgres://showlink:showlink@localhost:5432/showlink?sslmode=disable"
	}
	pool, err := pgxpool.New(ctx, url)
	if err != nil {
		panic(err)
	}
	defer pool.Close()
	if _, err = pool.Exec(ctx, "CREATE TABLE IF NOT EXISTS schema_migrations(version text PRIMARY KEY, applied_at timestamptz NOT NULL DEFAULT now())"); err != nil {
		panic(err)
	}
	paths, err := filepath.Glob("migrations/*.up.sql")
	if err != nil {
		panic(err)
	}
	sort.Strings(paths)
	for _, path := range paths {
		version := filepath.Base(path)
		var applied bool
		if err = pool.QueryRow(ctx, "SELECT EXISTS(SELECT 1 FROM schema_migrations WHERE version=$1)", version).Scan(&applied); err != nil {
			panic(err)
		}
		if applied {
			continue
		}
		data, readErr := os.ReadFile(path)
		if readErr != nil {
			panic(readErr)
		}
		tx, beginErr := pool.Begin(ctx)
		if beginErr != nil {
			panic(beginErr)
		}
		if _, err = tx.Exec(ctx, string(data)); err != nil {
			_ = tx.Rollback(ctx)
			panic(err)
		}
		if _, err = tx.Exec(ctx, "INSERT INTO schema_migrations(version) VALUES($1)", version); err != nil {
			_ = tx.Rollback(ctx)
			panic(err)
		}
		if err = tx.Commit(ctx); err != nil {
			panic(err)
		}
		fmt.Println("applied", version)
	}
}
