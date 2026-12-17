package services

import (
	"errors"
	"math"

	"gonum.org/v1/gonum/mat"
)

func ValidateMatrix(matrix [][]float64) error {
	if len(matrix) == 0 {
		return errors.New("La matriz no puede estar vacía")
	}

	columns := len(matrix[0])
	if columns == 0 {
		return errors.New("La matriz debe tener al menos una columna")
	}

	for i, row := range matrix {
		if len(row) != columns {
			return errors.New("La matriz debe ser rectangular")
		}
		for _, value := range row {
			if math.IsNaN(value) || math.IsInf(value, 0) {
				return errors.New("La matriz contiene valores no válidos")
			}
		}

		_ = i
	}
	return nil
}

func RotateMatrix(matrix [][]float64) [][]float64 {
	rows := len(matrix)
	columns := len(matrix[0])
	rotated := make([][]float64, columns)
	for i := range rotated {
		rotated[i] = make([]float64, rows)
	}
	for i := 0; i < rows; i++ {
		for j := 0; j < columns; j++ {
			rotated[j][rows-1-i] = matrix[i][j]
		}
	}
	return rotated
}

func QRFactorization(matrix [][]float64)([][]float64, [][]float64, error) {
	rows := len(matrix)
	columns := len(matrix[0])

	data := make([]float64,0, rows*columns)
	for _, row := range matrix {
		data = append(data, row...)
	}

	input := mat.NewDense(rows, columns, data)

	var qr mat.QR
	qr.Factorize(input)

	var q mat.Dense
	var r mat.Dense

	qr.QTo(&q)
	qr.RTo(&r)

	qRows, qColumns := q.Dims()
	rRows, rColumns := r.Dims()

	qResult := make([][]float64, qRows)
	for i := 0; i < qRows; i++{
		qResult[i] = make([]float64, qColumns)
		for j := 0; j < qColumns; j++{
			qResult[i][j] = q.At(i, j)
		}
	}
	rResult := make([][]float64, rRows)
	for i := 0; i < rRows; i++{
		rResult[i] = make([]float64, rColumns)
		for j := 0; j < rColumns; j++{
			rResult[i][j] = r.At(i, j)
		}
	}

	return qResult, rResult, nil
}