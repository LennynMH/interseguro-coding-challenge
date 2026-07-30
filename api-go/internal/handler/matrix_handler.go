package handler

import (
	"errors"
	"strings"

	"github.com/gofiber/fiber/v2"

	"github.com/interseguro/api-go/internal/domain"
	"github.com/interseguro/api-go/internal/service"
)

type MatrixHandler struct {
	service *service.MatrixService
}

func NewMatrixHandler(service *service.MatrixService) *MatrixHandler {
	return &MatrixHandler{service: service}
}

type matrixRequest struct {
	Matrix domain.Matrix `json:"matrix"`
}

func (h *MatrixHandler) Health(c *fiber.Ctx) error {
	return c.JSON(fiber.Map{
		"status":  "ok",
		"service": "api-go",
	})
}

func (h *MatrixHandler) ProcessMatrix(c *fiber.Ctx) error {
	var req matrixRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "JSON inválido: se espera { \"matrix\": [[...]] }",
		})
	}

	token, _ := c.Locals("token").(string)
	result, err := h.service.Process(req.Matrix, token)
	if err != nil {
		if isClientError(err) {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
				"error": err.Error(),
			})
		}
		return c.Status(fiber.StatusBadGateway).JSON(fiber.Map{
			"error": err.Error(),
		})
	}

	return c.JSON(result)
}

func isClientError(err error) bool {
	if errors.Is(err, domain.ErrEmptyMatrix) ||
		errors.Is(err, domain.ErrNonRectangular) ||
		errors.Is(err, domain.ErrInvalidDimension) {
		return true
	}

	msg := err.Error()
	if strings.Contains(msg, "obtener estadísticas") || strings.Contains(msg, "API Node") {
		return false
	}

	return strings.Contains(msg, "valor inválido")
}
