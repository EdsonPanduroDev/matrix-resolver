package config

import (
	"context"
	"fmt"
	"os"

	"github.com/jackc/pgx/v5/pgxpool"
)

func ConnectToDatabase() (*pgxpool.Pool, error){
	connStr := fmt.Sprintf(
		"postgres://%s:%s@%s:%s/%s?sslmode=disable",
		os.Getenv("POSTGRES_USER"),
		os.Getenv("POSTGRES_PASSWORD"),
		os.Getenv("POSTGRES_HOST"),
		os.Getenv("POSTGRES_PORT"),
		os.Getenv("POSTGRES_DB"),
	)

	connPool,err := pgxpool.New(context.Background(), connStr)
	if err != nil{
		return nil, fmt.Errorf("Error creating connection to database: %w", err)
	}

	if err := connPool.Ping(context.Background()); err != nil{
		connPool.Close()
		return nil, fmt.Errorf("error connecting to PostgreSQL; %w", err)
	}

	return connPool, nil
}