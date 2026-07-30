package handler

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gofiber/fiber/v2"

	"github.com/interseguro/api-go/internal/domain"
	"github.com/interseguro/api-go/internal/service"
)

type stubStats struct {
	resp domain.StatsResponse
}

func (s stubStats) GetStats(q, r domain.Matrix, authToken string) (domain.StatsResponse, error) {
	return s.resp, nil
}

func setupApp() *fiber.App {
	svc := service.NewMatrixService(stubStats{
		resp: domain.StatsResponse{
			Max: 1, Min: 0, Average: 0.5, Sum: 2,
			IsDiagonal: map[string]bool{"Q": false, "R": false},
		},
	})
	h := NewMatrixHandler(svc)
	app := fiber.New()
	app.Get("/health", h.Health)
	app.Post("/api/matrix", func(c *fiber.Ctx) error {
		c.Locals("token", "test-token")
		return h.ProcessMatrix(c)
	})
	return app
}

func TestHealth(t *testing.T) {
	app := setupApp()
	req := httptest.NewRequest(http.MethodGet, "/health", nil)
	resp, err := app.Test(req)
	if err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status=%d", resp.StatusCode)
	}
}

func TestProcessMatrix_OK(t *testing.T) {
	app := setupApp()
	body := []byte(`{"matrix":[[1,2],[3,4]]}`)
	req := httptest.NewRequest(http.MethodPost, "/api/matrix", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")

	resp, err := app.Test(req)
	if err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode != http.StatusOK {
		b, _ := io.ReadAll(resp.Body)
		t.Fatalf("status=%d body=%s", resp.StatusCode, b)
	}

	var out domain.ProcessResponse
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		t.Fatal(err)
	}
	if len(out.Q) == 0 || len(out.R) == 0 {
		t.Fatal("respuesta incompleta")
	}
}

func TestProcessMatrix_BadJSON(t *testing.T) {
	app := setupApp()
	req := httptest.NewRequest(http.MethodPost, "/api/matrix", bytes.NewReader([]byte(`{`)))
	req.Header.Set("Content-Type", "application/json")
	resp, err := app.Test(req)
	if err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("status=%d", resp.StatusCode)
	}
}

func TestProcessMatrix_EmptyMatrix(t *testing.T) {
	app := setupApp()
	req := httptest.NewRequest(http.MethodPost, "/api/matrix", bytes.NewReader([]byte(`{"matrix":[]}`)))
	req.Header.Set("Content-Type", "application/json")
	resp, err := app.Test(req)
	if err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("status=%d", resp.StatusCode)
	}
}
