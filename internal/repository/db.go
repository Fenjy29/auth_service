package repository

import (
	"context"
	"sync"

	"github.com/jackc/pgx/v5/pgxpool"
)

var (
	pool    *pgxpool.Pool
	once    sync.Once
	initErr error
)

func Connect(ctx context.Context, dsn string) (*pgxpool.Pool, error) {
	once.Do(func() {
		config, err := pgxpool.ParseConfig(dsn)
		if err != nil {
			initErr = err
			return
		}

		config.MaxConns = 20

		pool, err = pgxpool.NewWithConfig(ctx, config)
		if err != nil {
			initErr = err
			return
		}

		if err = pool.Ping(ctx); err != nil {
			initErr = err
			return
		}
	})

	return pool, initErr
}
