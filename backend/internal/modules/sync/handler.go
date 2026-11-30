package sync

import (
	"strconv"
	"strings"

	"github.com/gofiber/fiber/v3"

	"bms/internal/platform/httpx"
	"bms/internal/platform/middleware"
)

type Handler struct{ Svc *Service }

func (h *Handler) RegisterDevice(c fiber.Ctx) error {
	var in RegisterIn
	if err := httpx.Bind(c, &in); err != nil {
		return err
	}
	out, err := h.Svc.Register(c.Context(), middleware.Principal(c), in)
	return httpx.Created(c, out, err)
}

func (h *Handler) List(c fiber.Ctx) error {
	out, err := h.Svc.List(c.Context(), middleware.Principal(c))
	return httpx.OK(c, out, err)
}

func (h *Handler) Heartbeat(c fiber.Ctx) error {
	id, err := httpx.UUIDParam(c, "id")
	if err != nil {
		return err
	}
	var body struct {
		PendingCount int    `json:"pending_count"`
		AppVersion   string `json:"app_version"`
	}
	if err := httpx.BindOptional(c, &body); err != nil {
		return err
	}
	out, err := h.Svc.Heartbeat(c.Context(), middleware.Principal(c), id, body.PendingCount, body.AppVersion)
	return httpx.OK(c, out, err)
}

func (h *Handler) Deactivate(c fiber.Ctx) error {
	id, err := httpx.UUIDParam(c, "id")
	if err != nil {
		return err
	}
	if err := h.Svc.Deactivate(c.Context(), middleware.Principal(c), id); err != nil {
		return err
	}
	return c.SendStatus(fiber.StatusNoContent)
}

func (h *Handler) Reserve(c fiber.Ctx) error {
	id, err := httpx.UUIDParam(c, "id")
	if err != nil {
		return err
	}
	var in BlockIn
	if err := httpx.BindOptional(c, &in); err != nil {
		return err
	}
	out, err := h.Svc.Reserve(c.Context(), middleware.Principal(c), id, in)
	return httpx.Created(c, out, err)
}

func (h *Handler) Release(c fiber.Ctx) error {
	id, err := httpx.UUIDParam(c, "id")
	if err != nil {
		return err
	}
	block, err := httpx.UUIDParam(c, "block_id")
	if err != nil {
		return err
	}
	if err := h.Svc.Release(c.Context(), middleware.Principal(c), id, block); err != nil {
		return err
	}
	return c.SendStatus(fiber.StatusNoContent)
}

func (h *Handler) Changes(c fiber.Ctx) error {
	since, _ := strconv.ParseInt(c.Query("since"), 10, 64)
	limit, _ := strconv.Atoi(c.Query("limit"))
	out, err := h.Svc.Changes(c.Context(), middleware.Principal(c), since, splitTypes(c.Query("types")), limit)
	return httpx.OK(c, out, err)
}

func (h *Handler) Bootstrap(c fiber.Ctx) error {
	limit, _ := strconv.Atoi(c.Query("limit"))
	out, err := h.Svc.Bootstrap(c.Context(), middleware.Principal(c), splitTypes(c.Query("types")), c.Query("after"), limit)
	return httpx.OK(c, out, err)
}

func splitTypes(raw string) []string {
	if strings.TrimSpace(raw) == "" {
		return nil
	}
	return strings.Split(raw, ",")
}

func Register(r fiber.Router, h *Handler) {
	manage := middleware.RequireAny("settings.manage", "shop.sale.view_all")
	sell := middleware.RequireAny("shop.sale.create", "services.project.manage", "settings.manage")
	r.Get("/devices", manage, h.List)
	r.Post("/devices", manage, h.RegisterDevice)
	r.Post("/devices/:id/heartbeat", h.Heartbeat)
	r.Post("/devices/:id/deactivate", manage, h.Deactivate)
	r.Post("/devices/:id/number-blocks", sell, middleware.Idempotent(), h.Reserve)
	r.Post("/devices/:id/number-blocks/:block_id/release", sell, middleware.Idempotent(), h.Release)
	r.Get("/sync/bootstrap", h.Bootstrap)
	r.Get("/sync/changes", h.Changes)
}
