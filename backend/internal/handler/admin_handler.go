package handler

import (
	"encoding/json"
	"errors"
	"strconv"

	"github.com/go-sql-driver/mysql"
	"github.com/gofiber/fiber/v2"

	"hitung-gizi-api/internal/model"
	"hitung-gizi-api/internal/repository"
)

type AdminHandler struct {
	users       *repository.UserRepository
	calculators *repository.CalculatorRepository
}

func NewAdminHandler(users *repository.UserRepository, calculators *repository.CalculatorRepository) *AdminHandler {
	return &AdminHandler{
		users:       users,
		calculators: calculators,
	}
}

func (h *AdminHandler) ListCalculators(c *fiber.Ctx) error {
	items, err := h.calculators.List(c.Context(), c.Query("q"), c.Query("category"), true)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "failed to list calculators"})
	}
	return c.JSON(fiber.Map{"items": items})
}

func (h *AdminHandler) ListUsers(c *fiber.Ctx) error {
	users, err := h.users.ListAll(c.Context())
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "failed to list users"})
	}
	return c.JSON(fiber.Map{"items": users})
}

type updateUserRequest struct {
	Role     string `json:"role"`
	IsActive bool   `json:"is_active"`
}

func (h *AdminHandler) UpdateUser(c *fiber.Ctx) error {
	id, err := strconv.ParseUint(c.Params("id"), 10, 64)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "invalid user id"})
	}

	var req updateUserRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "invalid request body"})
	}
	if req.Role != model.RoleUser && req.Role != model.RoleAdmin {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "role must be 'user' or 'admin'"})
	}

	if err := h.users.UpdateRoleAndStatus(c.Context(), id, req.Role, req.IsActive); err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "user not found"})
		}
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "failed to update user"})
	}

	return c.JSON(fiber.Map{"message": "user updated"})
}

type createCalculatorRequest struct {
	Slug       string          `json:"slug"`
	Name       string          `json:"name"`
	Category   string          `json:"category"`
	ShortDesc  string          `json:"short_desc"`
	IconName   string          `json:"icon_name"`
	IsActive   *bool           `json:"is_active"`
	SortOrder  uint16          `json:"sort_order"`
	Fields     json.RawMessage `json:"fields"`
	References json.RawMessage `json:"references"`
}

func (h *AdminHandler) CreateCalculator(c *fiber.Ctx) error {
	var req createCalculatorRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "invalid request body"})
	}
	if req.Slug == "" || req.Name == "" || req.Category == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "slug, name, and category are required"})
	}
	if len(req.Fields) == 0 {
		req.Fields = json.RawMessage("[]")
	}
	if len(req.References) == 0 {
		req.References = json.RawMessage("[]")
	}

	isActive := true
	if req.IsActive != nil {
		isActive = *req.IsActive
	}
	if req.IconName == "" {
		req.IconName = "calculator"
	}

	meta := &model.CalculatorMeta{
		Slug:           req.Slug,
		Name:           req.Name,
		Category:       req.Category,
		ShortDesc:      req.ShortDesc,
		IconName:       req.IconName,
		IsActive:       isActive,
		SortOrder:      req.SortOrder,
		FormSchemaJSON: req.Fields,
		ReferencesJSON: req.References,
	}

	if err := h.calculators.Create(c.Context(), meta); err != nil {
		var mysqlErr *mysql.MySQLError
		if errors.As(err, &mysqlErr) && mysqlErr.Number == 1062 {
			return c.Status(fiber.StatusConflict).JSON(fiber.Map{"error": "calculator slug already exists"})
		}
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "failed to create calculator"})
	}

	return c.Status(fiber.StatusCreated).JSON(meta)
}

type updateCalculatorStatusRequest struct {
	IsActive bool `json:"is_active"`
}

func (h *AdminHandler) UpdateCalculatorStatus(c *fiber.Ctx) error {
	slug := c.Params("slug")
	var req updateCalculatorStatusRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "invalid request body"})
	}

	if err := h.calculators.UpdateStatus(c.Context(), slug, req.IsActive); err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "calculator not found"})
		}
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "failed to update calculator"})
	}

	return c.JSON(fiber.Map{"message": "calculator status updated"})
}
