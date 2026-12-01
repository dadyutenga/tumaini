package sync

import (
	"github.com/gofiber/fiber/v3"

	"bms/internal/kernel/deps"
)

func Mount(r fiber.Router, d deps.Deps) *Service {
	svc := New(d.DB, d.Audit, d.Clock)
	Register(r, &Handler{Svc: svc})
	return svc
}
