package domain

import (
	"errors"
	"fmt"
	"math"
)

var (
	ErrEmptyMatrix      = errors.New("la matriz no puede estar vacía")
	ErrNonRectangular   = errors.New("la matriz debe ser rectangular (todas las filas con la misma longitud)")
	ErrInvalidDimension = errors.New("la matriz debe tener al menos una fila y una columna")
)

// Matrix representa una matriz rectangular de números reales.
type Matrix [][]float64

// QRResult contiene la factorización A = Q · R.
type QRResult struct {
	Q Matrix `json:"Q"`
	R Matrix `json:"R"`
}

// StatsResponse es el contrato que devuelve la API Node.
type StatsResponse struct {
	Max        float64          `json:"max"`
	Min        float64          `json:"min"`
	Average    float64          `json:"average"`
	Sum        float64          `json:"sum"`
	IsDiagonal map[string]bool  `json:"isDiagonal"`
}

// ProcessResponse es la respuesta unificada hacia el cliente.
type ProcessResponse struct {
	Q     Matrix        `json:"Q"`
	R     Matrix        `json:"R"`
	Stats StatsResponse `json:"stats"`
}

// Validate comprueba que la matriz no esté vacía y sea rectangular.
func Validate(m Matrix) error {
	if len(m) == 0 {
		return ErrEmptyMatrix
	}
	cols := len(m[0])
	if cols == 0 {
		return ErrInvalidDimension
	}
	for i, row := range m {
		if len(row) != cols {
			return fmt.Errorf("%w: fila %d tiene %d columnas, se esperaban %d", ErrNonRectangular, i, len(row), cols)
		}
		for j, v := range row {
			if math.IsNaN(v) || math.IsInf(v, 0) {
				return fmt.Errorf("valor inválido en [%d][%d]", i, j)
			}
		}
	}
	return nil
}

// Dims retorna filas y columnas.
func Dims(m Matrix) (rows, cols int) {
	if len(m) == 0 {
		return 0, 0
	}
	return len(m), len(m[0])
}
