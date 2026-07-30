package client

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/interseguro/api-go/internal/domain"
)

// StatsClient llama a la API Node para obtener estadísticas.
type StatsClient struct {
	baseURL    string
	httpClient *http.Client
}

func NewStatsClient(baseURL string) *StatsClient {
	return &StatsClient{
		baseURL: baseURL,
		httpClient: &http.Client{
			Timeout: 15 * time.Second,
		},
	}
}

type statsRequest struct {
	Matrices map[string]domain.Matrix `json:"matrices"`
}

// GetStats envía Q y R a la API Node y retorna las estadísticas.
func (c *StatsClient) GetStats(q, r domain.Matrix, authToken string) (domain.StatsResponse, error) {
	payload := statsRequest{
		Matrices: map[string]domain.Matrix{
			"Q": q,
			"R": r,
		},
	}

	body, err := json.Marshal(payload)
	if err != nil {
		return domain.StatsResponse{}, fmt.Errorf("serializar request de stats: %w", err)
	}

	url := c.baseURL + "/api/stats"
	req, err := http.NewRequest(http.MethodPost, url, bytes.NewReader(body))
	if err != nil {
		return domain.StatsResponse{}, fmt.Errorf("crear request de stats: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	if authToken != "" {
		req.Header.Set("Authorization", "Bearer "+authToken)
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return domain.StatsResponse{}, fmt.Errorf("llamar API Node: %w", err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return domain.StatsResponse{}, fmt.Errorf("leer respuesta de stats: %w", err)
	}

	if resp.StatusCode >= 400 {
		return domain.StatsResponse{}, fmt.Errorf("API Node respondió %d: %s", resp.StatusCode, string(respBody))
	}

	var stats domain.StatsResponse
	if err := json.Unmarshal(respBody, &stats); err != nil {
		return domain.StatsResponse{}, fmt.Errorf("parsear respuesta de stats: %w", err)
	}

	return stats, nil
}
