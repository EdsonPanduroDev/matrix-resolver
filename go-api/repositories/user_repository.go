package repositories

import (
	"context"
	"errors"
	"technical-challenge/go-api/models"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

var ErrEmailExist = errors.New("El correo ya está registrado")

type UserRepository struct {
	database *pgxpool.Pool
}

func NewUserRepository(database *pgxpool.Pool) *UserRepository {
	return &UserRepository{
		database: database,
	}
}

func (repository *UserRepository) CreateUser(user models.User, passwordHash string) (models.User, error) {
	query := `
        INSERT INTO users (name, email, password_hash)
        VALUES ($1, $2, $3)
        RETURNING id, name, email
    `

	err := repository.database.QueryRow(
		context.Background(),
		query,
		user.Name,
		user.Email,
		passwordHash,
	).Scan(
		&user.ID,
		&user.Name,
		&user.Email,
	)

	if err != nil{
		var postgresError *pgconn.PgError
		if errors.As(err, &postgresError) && postgresError.Code == "23505" {
			return models.User{}, ErrEmailExist 
		}

		return models.User{}, err
	}

	return user, nil
}

func (repository *UserRepository) FindByEmailWithPwd(email string)(models.User, error){
	var user models.User

	query := `
       SELECT id, name, email, password_hash
       FROM users
       WHERE LOWER(email) = LOWER($1)
    `

	err := repository.database.QueryRow(
		context.Background(),
		query,
		email,
	).Scan(
		&user.ID,
		&user.Name,
		&user.Email,
		&user.PasswordHash,
	)

	if err != nil{
		if errors.Is(err, pgx.ErrNoRows){
			return models.User{}, err
		}

		return models.User{}, err
	}

	return user, nil
}