package services

import (
	"math"
	"testing"

	"gonum.org/v1/gonum/mat"
)

func TestValidateMatrix(t *testing.T){
	tests := []struct {
		name string
		matrix [][]float64
		wantErr bool
	}{
		{
			name:    "Matriz válida",
			matrix:  [][]float64{{1, 2}, {3, 4}},
			wantErr: false,
		},
		{
			name:    "Matriz vacía",
			matrix:  [][]float64{},
			wantErr: true,
		},
		{
			name:    "Matriz irregular",
			matrix:  [][]float64{{1, 2}, {3}},
			wantErr: true,
		},
		{
			name:    "Matriz sin columnas",
			matrix:  [][]float64{{}, {}},
			wantErr: true,
		},
		{
			name:    "Valor NaN",
			matrix:  [][]float64{{1, math.NaN()}},
			wantErr: true,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T){
			err:= ValidateMatrix(test.matrix)

			if (err != nil) != test.wantErr{
				t.Errorf("ValidateMatrix() error = %v, wantErr = %v", err, test.wantErr)
			}
		})
	}
}

func TestRotateMatrix(t *testing.T){
	input := [][]float64{
		{1,2,3},
		{4,5,6},
	}

	expected := [][]float64{
		{4,1},
		{5,2},
		{6,3},
	}

	result := RotateMatrix(input)
	for i := range expected {
		for j := range expected[i] {
			if result[i][j] != expected[i][j] {
				t.Errorf("Posición [%d][%d]: esperado %v, obtenido %v", i, j, expected[i][j], result[i][j])
			}
		}
	}
}

func TestQRFactorization(t *testing.T){
	input := [][]float64{
		{4, 1},
		{5, 2},
		{6, 3},
	}
	
	q, r, err := QRFactorization(input)

	if err != nil {
		t.Fatalf("Error en factorización QR: %v", err)
	}

	if len(q) != 3 || len(q[0]) != 3 {
		t.Fatal("Dimensiones incorrectas de Q")
	}

	if len(r) != 3 || len(r[0]) != 2 {
		t.Fatal("Dimensiones incorrectas de R")
	}

	qMatrix := mat.NewDense(3, 3, flatten(q))
	rMatrix := mat.NewDense(3, 2, flatten(r))

	var reconstructed mat.Dense
	reconstructed.Mul(qMatrix, rMatrix)

	for i := 0; i < 3; i++ {
		for j := 0; j < 2; j++ {
			if math.Abs(reconstructed.At(i, j)-input[i][j]) > 1e-8 {
				t.Errorf("QR no reconstruye A en [%d][%d]", i, j)
			}
		}
	}
}

func flatten(matrix [][]float64) []float64 {
	var result []float64

	for _, row := range matrix {
		result = append(result, row...)
	}

	return result
}