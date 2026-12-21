package link

import "github.com/jackc/pgx/v5/pgxpool"

type Repository struct {
	master *pgxpool.Pool
	slave  *pgxpool.Pool
}

func New(masterPool *pgxpool.Pool, slavePool *pgxpool.Pool) *Repository {
	return &Repository{
		master: masterPool,
		slave:  slavePool,
	}
}
