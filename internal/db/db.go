package db

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

func NewPool(ctx context.Context, url string) (*pgxpool.Pool, error) {

	db_config, err := pgxpool.ParseConfig(url)
	if err != nil {
		return nil, fmt.Errorf("db url could not be parsed- %w", err)
	}
	db_config.MaxConns = 10
	db_config.MinConns = 2

	pool, err := pgxpool.NewWithConfig(ctx, db_config)
	if err != nil {
		return nil, fmt.Errorf("failed to create database pool: %w", err)
	}

	pgCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	err = pool.Ping(pgCtx)

	if err != nil {
		pool.Close()
		return nil, fmt.Errorf("Database ping failed: %w", err)
	}

	return pool, nil

}
