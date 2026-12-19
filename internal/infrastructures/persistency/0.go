package persistency

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/maadiii/hexa/errors"
	"go.uber.org/fx"
)

func NewPgxPool(lc fx.Lifecycle, ctx context.Context, dsn string) (*pgxpool.Pool, error) {
	cfg, err := pgxpool.ParseConfig(dsn)
	if err != nil {
		return nil, err
	}

	pool, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		return nil, err
	}

	lc.Append(fx.Hook{
		OnStart: func(ctx context.Context) error {
			ctx, cancel := context.WithTimeout(ctx, 5*time.Second) //nolint
			defer cancel()

			err := pool.Ping(ctx)
			if err != nil {
				pool.Close()
			}

			return err
		},
		OnStop: func(ctx context.Context) error {
			pool.Close()

			return nil
		},
	})

	return pool, nil
}

func IsUniqueViolation(err error) bool {
	if pgErr, ok := errors.AsType[*pgconn.PgError](err); ok {
		return pgErr.Code == "23505" // unique_violation
	}

	return false
}
