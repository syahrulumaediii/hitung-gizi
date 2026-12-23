package handler

import (
	"errors"

	"github.com/gofiber/fiber/v2"

	"hitung-gizi-api/internal/calculator"
	"hitung-gizi-api/internal/repository"
)

type CalculatorHandler struct {
	repo     *repository.CalculatorRepository
	registry *calculator.Registry
}

func NewCalculatorHandler(repo *repository.CalculatorRepository, registry *calculator.Registry) *CalculatorHandler {
	return &CalculatorHandler{
		repo:     repo,
		registry: registry,
	}
}

func (h *CalculatorHandler) List(c *fiber.Ctx) error {
	q := c.Query("q")
	category := c.Query("category")

	items, err := h.repo.List(c.Context(), q, category, false)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "failed to fetch calculators"})
	}

	return c.JSON(fiber.Map{"items": items})
}

func (h *CalculatorHandler) Detail(c *fiber.Ctx) error {
	slug := c.Params("slug")
	meta, err := h.repo.FindBySlug(c.Context(), slug)
	if errors.Is(err, repository.ErrNotFound) || (err == nil && !meta.IsActive) {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "calculator not found"})
	}
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "failed to fetch calculator"})
	}

	return c.JSON(meta)
}

type calculateRequest struct {
	Inputs map[string]any `json:"inputs"`
}

func (h *CalculatorHandler) Calculate(c *fiber.Ctx) error {
	slug := c.Params("slug")

	calc, err := h.registry.Get(slug)
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "calculator engine not available"})
	}

	var req calculateRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "invalid request body"})
	}
	if req.Inputs == nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "inputs object is required"})
	}

	if err := calc.Validate(req.Inputs); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
	}

	result, err := calc.Calculate(req.Inputs)
	if err != nil {
		return c.Status(fiber.StatusUnprocessableEntity).JSON(fiber.Map{"error": err.Error()})
	}

	return c.JSON(result)
}
