package repositories

import (
	"github.com/jackc/pgx/v5/pgxpool"
)

type RefreshTokenRepository struct {
	database *pgxpool.Pool
}

func NewRefreshTokenRepository(database *pgxpool.Pool) *RefreshTokenRepository {
	return &RefreshTokenRepository{
		database: database,
	}
}