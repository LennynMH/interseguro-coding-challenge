package service

import (
	"errors"
	"math"
	"testing"

	"gonum.org/v1/gonum/mat"

	"github.com/interseguro/api-go/internal/domain"
)

type stubStats struct {
	resp      domain.StatsResponse
	err       error
	gotToken  string
}

func (s *stubStats) GetStats(q, r domain.Matrix, authToken string) (domain.StatsResponse, error) {
	s.gotToken = authToken
	if s.err != nil {
		return domain.StatsResponse{}, s.err
	}
	return s.resp, nil
}

func TestFactorizeQR_ReconstructsMatrix(t *testing.T) {
	input := domain.Matrix{
		{12, -51, 4},
		{6, 167, -68},
		{-4, 24, -41},
	}

	qr, err := FactorizeQR(input)
	if err != nil {
		t.Fatal(err)
	}

	q := matrixToDense(qr.Q)
	r := matrixToDense(qr.R)
	var product mat.Dense
	product.Mul(q, r)

	rows, cols := domain.Dims(input)
	for i := 0; i < rows; i++ {
		for j := 0; j < cols; j++ {
			got := product.At(i, j)
			want := input[i][j]
			if math.Abs(got-want) > 1e-8 {
				t.Fatalf("A[%d][%d]=%v, Q·R=%v", i, j, want, got)
			}
		}
	}
}

func TestProcess_ValidationError(t *testing.T) {
	svc := NewMatrixService(&stubStats{})
	_, err := svc.Process(domain.Matrix{}, "tok")
	if !errors.Is(err, domain.ErrEmptyMatrix) {
		t.Fatalf("esperaba ErrEmptyMatrix, got %v", err)
	}
}

func TestProcess_WithStats(t *testing.T) {
	stub := &stubStats{
		resp: domain.StatsResponse{
			Max: 10, Min: -1, Average: 2, Sum: 8,
			IsDiagonal: map[string]bool{"Q": false, "R": true},
		},
	}
	svc := NewMatrixService(stub)

	out, err := svc.Process(domain.Matrix{{1, 2}, {3, 4}}, "abc.token")
	if err != nil {
		t.Fatal(err)
	}
	if stub.gotToken != "abc.token" {
		t.Fatalf("token no reenviado: %q", stub.gotToken)
	}
	if len(out.Q) == 0 || len(out.R) == 0 {
		t.Fatal("Q/R vacíos")
	}
	if out.Stats.Max != 10 || !out.Stats.IsDiagonal["R"] {
		t.Fatalf("stats inesperadas: %+v", out.Stats)
	}
}

func TestProcess_StatsError(t *testing.T) {
	svc := NewMatrixService(&stubStats{err: errors.New("down")})
	_, err := svc.Process(domain.Matrix{{1, 0}, {0, 1}}, "")
	if err == nil {
		t.Fatal("esperaba error")
	}
}

func matrixToDense(m domain.Matrix) *mat.Dense {
	rows, cols := domain.Dims(m)
	data := make([]float64, 0, rows*cols)
	for _, row := range m {
		data = append(data, row...)
	}
	return mat.NewDense(rows, cols, data)
}
