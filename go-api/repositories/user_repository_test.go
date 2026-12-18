package repositories

import (
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
)

func TestNewUserRepositorySuccess(t *testing.T) {
	database := &pgxpool.Pool{}
	repository := NewUserRepository(database)

	if repository == nil || repository.database != database {
		t.Fatal("se esperaba que el repositorio use el pool proporcionado")
	}
}
