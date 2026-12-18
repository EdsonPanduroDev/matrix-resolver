package repositories

import (
	"context"
	"encoding/json"
	"errors"

	"github.com/jackc/pgx/v5/pgxpool"
)

var ErrInvalidRefreshToken = errors.New("refresh token inválido")

type MatrixHistoryRepository struct {
	database *pgxpool.Pool
}

func NewMatrixHistoryRepository(database *pgxpool.Pool) *MatrixHistoryRepository {
	return &MatrixHistoryRepository{
		database: database,
	}
}

func (repository *MatrixHistoryRepository) SaveMatrixHistory(
	userID int64,
	original interface{},
	rotated interface{},
	q interface{},
	matrixR interface{},
	statistics interface{},
) error {
	originalJSON, err := json.Marshal(original)
	if err != nil {
		return err
	}

	rotatedJSON, err := json.Marshal(rotated)
	if err != nil {
		return err
	}

	qJSON, err := json.Marshal(q)
	if err != nil {
		return err
	}

	rJSON, err := json.Marshal(matrixR)
	if err != nil {
		return err
	}

	statisticsJSON, err := json.Marshal(statistics)
	if err != nil {
		return err
	}

	_, err = repository.database.Exec(
		context.Background(),
		`INSERT INTO matrix_history (
			user_id,
			original_matrix,
			rotated_matrix,
			q_matrix,
			r_matrix,
			statistics
		) VALUES ($1, $2::jsonb, $3::jsonb, $4::jsonb, $5::jsonb, $6::jsonb)`,
		userID,
		originalJSON,
		rotatedJSON,
		qJSON,
		rJSON,
		statisticsJSON,
	)

	return err
}