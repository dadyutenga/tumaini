package customers

import (
	"github.com/gofiber/fiber/v3"

	"bms/internal/kernel/deps"
)

// Mount builds the module from the shared services and registers its routes,
// approval hooks and background jobs.
func Mount(r fiber.Router, d deps.Deps) *Service {
	svc := New(d.DB, d.Audit, d.Clock)
	svc.Outbound = d.Outbound
	svc.Notify = d.Notify
	Register(r, &Handler{Svc: svc})
	return svc
}
