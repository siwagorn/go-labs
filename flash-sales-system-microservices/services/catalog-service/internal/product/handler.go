package product

import (
	"errors"

	"github.com/gofiber/fiber/v3"
)

type Handler struct {
	svc *Service
}

func NewHandler(svc *Service) *Handler {
	return &Handler{svc: svc}
}

func (h *Handler) RegisterRoutes(r fiber.Router) {
	g := r.Group("/products")
	g.Post("/", h.Create)
	g.Get("/", h.List)
	g.Get("/:sku", h.GetBySKU)
	g.Patch("/:sku/flash-sale", h.UpdateFlashSale)
}

func (h *Handler) Create(c fiber.Ctx) error {
	var req CreateProductRequest
	if err := c.Bind().JSON(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "invalid json body"})
	}

	p, err := h.svc.Create(c.Context(), req)
	if err != nil {
		return handleError(c, err)
	}
	return c.Status(fiber.StatusCreated).JSON(p)
}

func (h *Handler) List(c fiber.Ctx) error {
	products, err := h.svc.List(c.Context())
	if err != nil {
		return handleError(c, err)
	}
	return c.JSON(products)
}

func (h *Handler) GetBySKU(c fiber.Ctx) error {
	p, err := h.svc.GetBySKU(c.Context(), c.Params("sku"))
	if err != nil {
		return handleError(c, err)
	}
	return c.JSON(p)
}

func (h *Handler) UpdateFlashSale(c fiber.Ctx) error {
	var req UpdateFlashSaleRequest
	if err := c.Bind().JSON(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "invalid json body"})
	}

	p, err := h.svc.UpdateFlashSale(c.Context(), c.Params("sku"), req)
	if err != nil {
		return handleError(c, err)
	}
	return c.JSON(p)
}

func handleError(c fiber.Ctx, err error) error {
	switch {
	case errors.Is(err, ErrInvalidInput):
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
	case errors.Is(err, ErrNotFound):
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": err.Error()})
	case errors.Is(err, ErrDuplicate):
		return c.Status(fiber.StatusConflict).JSON(fiber.Map{"error": err.Error()})
	default:
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "internal server error"})
	}
}
