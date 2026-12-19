package order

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
	g := r.Group("/orders")
	g.Post("/", h.Create)
	g.Get("/:id", h.GetByID)
	g.Post("/:id/cancel", h.Cancel)
}

func (h *Handler) Create(c fiber.Ctx) error {
	idempotencyKey := c.Get("Idempotency-Key")
	if idempotencyKey == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "missing Idempotency-Key header"})
	}

	var req CreateOrderRequest
	if err := c.Bind().JSON(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "invalid json body"})
	}

	o, existed, err := h.svc.Create(c.Context(), idempotencyKey, req)
	if err != nil {
		return handleError(c, err)
	}

	if existed {
		return c.Status(fiber.StatusOK).JSON(o)
	}
	return c.Status(fiber.StatusAccepted).JSON(o)
}

func (h *Handler) GetByID(c fiber.Ctx) error {
	o, err := h.svc.GetByID(c.Context(), c.Params("id"))
	if err != nil {
		return handleError(c, err)
	}
	return c.JSON(o)
}

func (h *Handler) Cancel(c fiber.Ctx) error {
	o, err := h.svc.Cancel(c.Context(), c.Params("id"))
	if err != nil {
		return handleError(c, err)
	}
	return c.JSON(o)
}

func handleError(c fiber.Ctx, err error) error {
	switch {
	case errors.Is(err, ErrInvalidInput):
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
	case errors.Is(err, ErrNotFound):
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": err.Error()})
	case errors.Is(err, ErrInvalidState):
		return c.Status(fiber.StatusConflict).JSON(fiber.Map{"error": err.Error()})
	default:
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "internal server error"})
	}
}
