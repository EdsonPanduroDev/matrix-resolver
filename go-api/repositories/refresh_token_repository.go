package repositories

import (
	"context"
	"time"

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

func (repository *RefreshTokenRepository) CreateRefreshToken(userID int64, tokenHash string, expiresAt time.Time) error {
	query := `
        INSERT INTO refresh_tokens (user_id, token_hash, expires_at)
        VALUES ($1, $2, $3)
    `

	_, err:= repository.database.Exec(
		context.Background(),
		query,
		userID,
		tokenHash,
		expiresAt,
	)

	return err
}

func (repository *RefreshTokenRepository) Revoke(tokenHash string) error {
	query := `
        UPDATE refresh_tokens
        SET revoked_at = CURRENT_TIMESTAMP
        WHERE token_hash = $1
          AND revoked_at IS NULL
    `

    _, err := repository.database.Exec(
        context.Background(),
        query,
        tokenHash,
    )

    return err
}