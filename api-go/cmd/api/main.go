package main

import (
	"log"
	"os"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/fiber/v2/middleware/logger"
	"github.com/gofiber/fiber/v2/middleware/recover"

	"github.com/interseguro/api-go/internal/auth"
	"github.com/interseguro/api-go/internal/client"
	"github.com/interseguro/api-go/internal/handler"
	"github.com/interseguro/api-go/internal/service"
)

func main() {
	port := envOr("PORT", "3000")
	nodeAPIURL := envOr("NODE_API_URL", "http://localhost:3001")

	statsClient := client.NewStatsClient(nodeAPIURL)
	matrixService := service.NewMatrixService(statsClient)
	matrixHandler := handler.NewMatrixHandler(matrixService)

	app := fiber.New(fiber.Config{
		AppName: "Interseguro API Go",
	})

	app.Use(recover.New())
	app.Use(logger.New())
	app.Use(cors.New())

	app.Get("/health", matrixHandler.Health)
	app.Post("/api/auth/login", auth.LoginHandler)
	app.Post("/api/matrix", auth.Middleware(), matrixHandler.ProcessMatrix)

	log.Printf("api-go escuchando en :%s (NODE_API_URL=%s)", port, nodeAPIURL)
	if err := app.Listen(":" + port); err != nil {
		log.Fatal(err)
	}
}

func envOr(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
