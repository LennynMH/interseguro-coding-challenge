package service

import (
	"fmt"

	"gonum.org/v1/gonum/mat"

	"github.com/interseguro/api-go/internal/domain"
)

// StatsProvider obtiene estadísticas a partir de Q y R.
type StatsProvider interface {
	GetStats(q, r domain.Matrix, authToken string) (domain.StatsResponse, error)
}

// MatrixService orquesta validación, QR y llamada a estadísticas.
type MatrixService struct {
	statsClient StatsProvider
}

func NewMatrixService(statsClient StatsProvider) *MatrixService {
	return &MatrixService{statsClient: statsClient}
}

// Process valida la matriz, calcula QR y obtiene estadísticas desde Node.
func (s *MatrixService) Process(input domain.Matrix, authToken string) (domain.ProcessResponse, error) {
	if err := domain.Validate(input); err != nil {
		return domain.ProcessResponse{}, err
	}

	qr, err := FactorizeQR(input)
	if err != nil {
		return domain.ProcessResponse{}, err
	}

	stats, err := s.statsClient.GetStats(qr.Q, qr.R, authToken)
	if err != nil {
		return domain.ProcessResponse{}, fmt.Errorf("obtener estadísticas: %w", err)
	}

	return domain.ProcessResponse{
		Q:     qr.Q,
		R:     qr.R,
		Stats: stats,
	}, nil
}

// FactorizeQR calcula la factorización económica A = Q · R con gonum.
func FactorizeQR(input domain.Matrix) (domain.QRResult, error) {
	rows, cols := domain.Dims(input)
	data := make([]float64, 0, rows*cols)
	for _, row := range input {
		data = append(data, row...)
	}

	a := mat.NewDense(rows, cols, data)
	var qr mat.QR
	qr.Factorize(a)

	// Forma económica: Q es m×min(m,n), R es min(m,n)×n
	k := cols
	if rows < cols {
		k = rows
	}

	q := mat.NewDense(rows, k, nil)
	r := mat.NewDense(k, cols, nil)
	qr.QTo(q)
	qr.RTo(r)

	return domain.QRResult{
		Q: denseToMatrix(q),
		R: denseToMatrix(r),
	}, nil
}

func denseToMatrix(d *mat.Dense) domain.Matrix {
	rows, cols := d.Dims()
	out := make(domain.Matrix, rows)
	for i := 0; i < rows; i++ {
		out[i] = make([]float64, cols)
		for j := 0; j < cols; j++ {
			out[i][j] = d.At(i, j)
		}
	}
	return out
}
