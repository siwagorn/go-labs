package stock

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
	g := r.Group("/stocks")
	g.Post("/sync", h.Sync)
	g.Get("/:sku", h.Get)
	g.Post("/reserve", h.Reserve)
	g.Post("/release", h.Release)
}

func (h *Handler) Sync(c fiber.Ctx) error {
	var req SyncStockRequest
	if err := c.Bind().JSON(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "invalid json body"})
	}

	res, err := h.svc.SyncStock(c.Context(), req)
	if err != nil {
		return handleError(c, err)
	}
	return c.JSON(res)
}

func (h *Handler) Get(c fiber.Ctx) error {
	res, err := h.svc.GetStock(c.Context(), c.Params("sku"))
	if err != nil {
		return handleError(c, err)
	}
	return c.JSON(res)
}

func (h *Handler) Reserve(c fiber.Ctx) error {
	var req ReserveRequest
	if err := c.Bind().JSON(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "invalid json body"})
	}

	alreadyReserved, err := h.svc.Reserve(c.Context(), req)
	if err != nil {
		return handleError(c, err)
	}

	status := "RESERVED"
	if alreadyReserved {
		status = "ALREADY_RESERVED"
	}
	return c.JSON(fiber.Map{
		"order_id": req.OrderID,
		"sku":      req.SKU,
		"status":   status,
	})
}

func (h *Handler) Release(c fiber.Ctx) error {
	var req ReleaseRequest
	if err := c.Bind().JSON(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "invalid json body"})
	}

	if err := h.svc.Release(c.Context(), req); err != nil {
		return handleError(c, err)
	}
	return c.JSON(fiber.Map{
		"order_id": req.OrderID,
		"sku":      req.SKU,
		"status":   "RELEASED",
	})
}

func handleError(c fiber.Ctx, err error) error {
	switch {
	case errors.Is(err, ErrInvalidInput):
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
	case errors.Is(err, ErrNotFound), errors.Is(err, ErrHoldNotFound):
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": err.Error()})
	case errors.Is(err, ErrInsufficientStock):
		return c.Status(fiber.StatusConflict).JSON(fiber.Map{"error": err.Error()})
	default:
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "internal server error"})
	}
}
