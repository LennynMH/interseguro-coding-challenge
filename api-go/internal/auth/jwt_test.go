package auth

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gofiber/fiber/v2"
)

func TestSignAndMiddleware(t *testing.T) {
	token, err := SignToken("demo")
	if err != nil {
		t.Fatal(err)
	}

	app := fiber.New()
	app.Get("/secure", Middleware(), func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{"ok": true, "user": c.Locals("user")})
	})

	req := httptest.NewRequest(http.MethodGet, "/secure", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	resp, err := app.Test(req)
	if err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status=%d", resp.StatusCode)
	}
}

func TestMiddleware_Unauthorized(t *testing.T) {
	app := fiber.New()
	app.Get("/secure", Middleware(), func(c *fiber.Ctx) error {
		return c.SendStatus(http.StatusOK)
	})

	req := httptest.NewRequest(http.MethodGet, "/secure", nil)
	resp, err := app.Test(req)
	if err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("status=%d", resp.StatusCode)
	}
}

func TestLoginHandler(t *testing.T) {
	app := fiber.New()
	app.Post("/api/auth/login", LoginHandler)

	body := []byte(`{"username":"demo","password":"demo123"}`)
	req := httptest.NewRequest(http.MethodPost, "/api/auth/login", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	resp, err := app.Test(req)
	if err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status=%d", resp.StatusCode)
	}

	var out map[string]string
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		t.Fatal(err)
	}
	if out["access_token"] == "" {
		t.Fatal("sin token")
	}
}
