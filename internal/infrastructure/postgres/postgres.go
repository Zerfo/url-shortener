package postgres

import (
	"context"
	"fmt"
	"os"
	config "url-shortener/internal/config"

	"github.com/jackc/pgx/v5/pgxpool"
)

var (
	MasterPool *pgxpool.Pool
	SlavePool  *pgxpool.Pool
)

func Initialize(ctx context.Context) (err error) {
	MasterPool, err = pgxpool.New(ctx, os.Getenv(config.EnvSQLDSNMaster))
	if err != nil {
		return fmt.Errorf("create master pool: %w", err)
	}

	SlavePool, err = pgxpool.New(ctx, os.Getenv(config.EnvSQLDSNSlave))
	if err != nil {
		MasterPool.Close()
		return fmt.Errorf("create slave pool: %w", err)
	}

	return nil
}

func Ping(ctx context.Context, pool *pgxpool.Pool) error {
	return pool.Ping(ctx)
}
