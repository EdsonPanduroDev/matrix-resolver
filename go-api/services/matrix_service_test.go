package services

import "testing"

func TestValidateMatrixSuccess(t *testing.T) {
	matrix := [][]float64{
		{1, 0},
		{0, 3},
	}

	if err := ValidateMatrix(matrix); err != nil {
		t.Fatalf("se esperaba una matriz válida, pero ocurrió: %v", err)
	}
}

func TestValidateMatrixError(t *testing.T) {
	matrix := [][]float64{
		{1, 2},
		{3},
	}

	if err := ValidateMatrix(matrix); err == nil {
		t.Fatal("se esperaba un error para una matriz no rectangular")
	}
}
