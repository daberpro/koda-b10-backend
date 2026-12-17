package configs

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"
)

func DBConnection() (*pgxpool.Pool, error) {
	url := "postgres://user:password@localhost:5432/db"
	return pgxpool.New(context.Background(), url)
}
