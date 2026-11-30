package services

import (
	"io"
	"strings"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"

	"errors"

	"bms/internal/platform/auth"
	"bms/internal/platform/export"
	"bms/internal/platform/httpx"
	"bms/internal/platform/idem"
	"bms/internal/platform/middleware"
)

type Handler struct {
	Svc     *Service
	BaseURL string
}

// call runs a service function that returns one value.
func call(fn func(c fiber.Ctx, p *auth.Principal) (any, error)) fiber.Handler {
	return func(c fiber.Ctx) error {
		v, err := fn(c, middleware.Principal(c))
		var stored *idem.Stored
		if errors.As(err, &stored) {
			return httpx.Send(c, stored.Status, stored.Body, nil)
		}
		return httpx.OK(c, v, err)
	}
}

func make201(fn func(c fiber.Ctx, p *auth.Principal) (any, error)) fiber.Handler {
	return func(c fiber.Ctx) error {
		v, err := fn(c, middleware.Principal(c))
		var stored *idem.Stored
		if errors.As(err, &stored) {
			return httpx.Send(c, stored.Status, stored.Body, nil)
		}
		return httpx.Created(c, v, err)
	}
}

// send runs an idempotent service function that returns status and body.
func send(fn func(c fiber.Ctx, p *auth.Principal) (int, []byte, error)) fiber.Handler {
	return func(c fiber.Ctx) error {
		st, body, err := fn(c, middleware.Principal(c))
		return httpx.Send(c, st, body, err)
	}
}

func pdfOut(c fiber.Ctx, name string, body []byte, err error) error {
	if err != nil {
		return err
	}
	return export.File(c, name, "application/pdf", body)
}

func idp(c fiber.Ctx) (uuid.UUID, error) { return httpx.UUIDParam(c, "id") }

// withID binds the request body into T and passes it with the :id param.
func withID[T any](fn func(c fiber.Ctx, p *auth.Principal, id uuid.UUID, in T) (any, error)) fiber.Handler {
	return call(func(c fiber.Ctx, p *auth.Principal) (any, error) {
		id, err := idp(c)
		if err != nil {
			return nil, err
		}
		var in T
		if err := httpx.Bind(c, &in); err != nil {
			return nil, err
		}
		return fn(c, p, id, in)
	})
}

func withIDOpt[T any](fn func(c fiber.Ctx, p *auth.Principal, id uuid.UUID, in T) (any, error)) fiber.Handler {
	return call(func(c fiber.Ctx, p *auth.Principal) (any, error) {
		id, err := idp(c)
		if err != nil {
			return nil, err
		}
		var in T
		if err := httpx.BindOptional(c, &in); err != nil {
			return nil, err
		}
		return fn(c, p, id, in)
	})
}

func withIDOnly(fn func(c fiber.Ctx, p *auth.Principal, id uuid.UUID) (any, error)) fiber.Handler {
	return call(func(c fiber.Ctx, p *auth.Principal) (any, error) {
		id, err := idp(c)
		if err != nil {
			return nil, err
		}
		return fn(c, p, id)
	})
}

type reasonIn struct {
	Reason string `json:"reason" validate:"required,max=300"`
}

func (h *Handler) paged(fn func(c fiber.Ctx, p *auth.Principal, page httpx.Page) ([]map[string]any, int, error)) fiber.Handler {
	return func(c fiber.Ctx) error {
		page := httpx.PageFrom(c)
		list, total, err := fn(c, middleware.Principal(c), page)
		return httpx.Paged(c, list, page, total, err)
	}
}

func uuidQ(c fiber.Ctx, key string) *uuid.UUID {
	id, err := httpx.QueryUUID(c, key)
	if err != nil {
		return nil
	}
	return id
}

// checkQ validates the uuid query parameters up front so a bad value is 400, not ignored.
func checkQ(c fiber.Ctx, keys ...string) error {
	for _, k := range keys {
		if _, err := httpx.QueryUUID(c, k); err != nil {
			return err
		}
	}
	return nil
}

func (h *Handler) Register(r fiber.Router) {
	s := h.Svc
	anyService := middleware.RequireAny(
		"services.catalog.manage", "services.client.view_all", "services.client.manage",
		"services.project.view_all", "services.project.manage", "services.quotation.manage",
		"services.quotation.draft", "services.invoice.manage", "services.invoice.draft",
		"services.design.view_all", "services.design.manage", "services.task.view_all",
		"services.task.manage", "services.renewal.manage", "services.contractor.manage",
	)

	// Clients
	clientRead := middleware.RequireAny("services.client.view_all", "services.client.manage")
	r.Get("/clients", clientRead, h.paged(func(c fiber.Ctx, p *auth.Principal, page httpx.Page) ([]map[string]any, int, error) {
		return s.ListClients(c.Context(), p, c.Query("q"), c.Query("status"), httpx.QueryBool(c, "is_active"), page)
	}))
	r.Post("/clients", middleware.Require("services.client.manage"), middleware.Idempotent(), make201(func(c fiber.Ctx, p *auth.Principal) (any, error) {
		var in ClientIn
		if err := httpx.Bind(c, &in); err != nil {
			return nil, err
		}
		return s.CreateClient(c.Context(), p, in)
	}))
	r.Get("/clients/:id", clientRead, withIDOnly(func(c fiber.Ctx, p *auth.Principal, id uuid.UUID) (any, error) {
		return s.GetClient(c.Context(), p, id)
	}))
	r.Put("/clients/:id", middleware.Require("services.client.manage"), withID(func(c fiber.Ctx, p *auth.Principal, id uuid.UUID, in ClientIn) (any, error) {
		return s.UpdateClient(c.Context(), p, id, in)
	}))
	r.Post("/clients/:id/convert", middleware.Require("services.client.manage"), withIDOnly(func(c fiber.Ctx, p *auth.Principal, id uuid.UUID) (any, error) {
		return s.SetClientStatus(c.Context(), p, id, "active")
	}))
	r.Post("/clients/:id/deactivate", middleware.Require("services.client.manage"), withIDOnly(func(c fiber.Ctx, p *auth.Principal, id uuid.UUID) (any, error) {
		return s.DeactivateClient(c.Context(), p, id)
	}))
	r.Get("/clients/:id/statement", middleware.RequireAny("services.invoice.manage", "services.invoice.draft", "services.client.view_all", "finance.debt.view"), func(c fiber.Ctx) error {
		id, err := idp(c)
		if err != nil {
			return err
		}
		from, to, err := httpx.Range(c)
		if err != nil {
			return err
		}
		data, err := s.ClientStatement(c.Context(), middleware.Principal(c), id, from, to)
		if err != nil {
			return err
		}
		switch strings.ToLower(c.Query("format")) {
		case "", "json":
			return c.JSON(httpx.Data(data))
		case "pdf":
			return export.File(c, "client-statement.pdf", "application/pdf", statementPDF(data))
		}
		return httpx.BadRequest("invalid_query", "format must be json or pdf")
	})
	r.Post("/clients/:id/statement/send", middleware.RequireAny("services.invoice.manage", "services.invoice.draft", "services.client.view_all", "finance.debt.view"), func(c fiber.Ctx) error {
		id, err := idp(c)
		if err != nil {
			return err
		}
		var body struct {
			Channel string `json:"channel"`
			From    string `json:"from"`
			To      string `json:"to"`
		}
		if err := httpx.BindOptional(c, &body); err != nil {
			return err
		}
		out, err := s.SendClientStatement(c.Context(), middleware.Principal(c), id, body.Channel, body.From, body.To, c.Get("Idempotency-Key"))
		return httpx.OK(c, out, err)
	})
	r.Post("/clients/:id/debt-reminder", middleware.Require("finance.debt.view"), func(c fiber.Ctx) error {
		id, err := idp(c)
		if err != nil {
			return err
		}
		var body struct {
			Channel string `json:"channel"`
		}
		if err := httpx.BindOptional(c, &body); err != nil {
			return err
		}
		out, err := s.SendClientDebtReminder(c.Context(), middleware.Principal(c), id, body.Channel)
		return httpx.OK(c, out, err)
	})

	// Service catalog
	r.Get("/service-catalog", anyService, h.paged(func(c fiber.Ctx, p *auth.Principal, page httpx.Page) ([]map[string]any, int, error) {
		all := false
		if b := httpx.QueryBool(c, "all"); b != nil {
			all = *b
		}
		return s.ListCatalog(c.Context(), p, c.Query("q"), c.Query("category"), all, page)
	}))
	r.Post("/service-catalog", middleware.Require("services.catalog.manage"), make201(func(c fiber.Ctx, p *auth.Principal) (any, error) {
		var in CatalogIn
		if err := httpx.Bind(c, &in); err != nil {
			return nil, err
		}
		return s.CreateCatalog(c.Context(), p, in)
	}))
	r.Get("/service-catalog/:id", anyService, withIDOnly(func(c fiber.Ctx, p *auth.Principal, id uuid.UUID) (any, error) {
		return s.GetCatalog(c.Context(), p, id)
	}))
	r.Put("/service-catalog/:id", middleware.Require("services.catalog.manage"), withID(func(c fiber.Ctx, p *auth.Principal, id uuid.UUID, in CatalogIn) (any, error) {
		return s.UpdateCatalog(c.Context(), p, id, in, in.Stages != nil || in.Documents != nil || in.PackageServices != nil)
	}))
	r.Post("/service-catalog/:id/deactivate", middleware.Require("services.catalog.manage"), withIDOnly(func(c fiber.Ctx, p *auth.Principal, id uuid.UUID) (any, error) {
		return s.SetCatalogActive(c.Context(), p, id, false)
	}))
	r.Post("/service-catalog/:id/activate", middleware.Require("services.catalog.manage"), withIDOnly(func(c fiber.Ctx, p *auth.Principal, id uuid.UUID) (any, error) {
		return s.SetCatalogActive(c.Context(), p, id, true)
	}))

	// Projects
	projectRead := middleware.RequireAny("services.project.view_all", "services.project.manage")
	r.Get("/projects", projectRead, h.paged(func(c fiber.Ctx, p *auth.Principal, page httpx.Page) ([]map[string]any, int, error) {
		if err := checkQ(c, "client_id", "owner_id"); err != nil {
			return nil, 0, err
		}
		late := httpx.QueryBool(c, "late")
		return s.ListProjects(c.Context(), p, ProjectFilter{Q: c.Query("q"), Status: c.Query("status"), ClientID: uuidQ(c, "client_id"), OwnerID: uuidQ(c, "owner_id"), Late: late != nil && *late}, page)
	}))
	r.Get("/projects/board", projectRead, call(func(c fiber.Ctx, p *auth.Principal) (any, error) { return s.ProjectBoard(c.Context(), p) }))
	r.Post("/projects", middleware.Require("services.project.manage"), middleware.Idempotent(), make201(func(c fiber.Ctx, p *auth.Principal) (any, error) {
		var in ProjectIn
		if err := httpx.Bind(c, &in); err != nil {
			return nil, err
		}
		return s.CreateProject(c.Context(), p, in)
	}))
	r.Get("/projects/:id", projectRead, withIDOnly(func(c fiber.Ctx, p *auth.Principal, id uuid.UUID) (any, error) {
		return s.GetProject(c.Context(), p, id)
	}))
	r.Put("/projects/:id", middleware.Require("services.project.manage"), middleware.Idempotent(), withID(func(c fiber.Ctx, p *auth.Principal, id uuid.UUID, in ProjectPatch) (any, error) {
		return s.UpdateProject(c.Context(), p, id, in)
	}))
	r.Post("/projects/:id/stages", middleware.Require("services.project.manage"), withID(func(c fiber.Ctx, p *auth.Principal, id uuid.UUID, in StageIn2) (any, error) {
		return s.AddStage(c.Context(), p, id, in)
	}))
	r.Put("/projects/:id/stages/:stage_id", middleware.Require("services.project.manage"), call(func(c fiber.Ctx, p *auth.Principal) (any, error) {
		id, err := idp(c)
		if err != nil {
			return nil, err
		}
		stage, err := httpx.UUIDParam(c, "stage_id")
		if err != nil {
			return nil, err
		}
		var in StagePatch
		if err := httpx.Bind(c, &in); err != nil {
			return nil, err
		}
		return s.UpdateStage(c.Context(), p, id, stage, in)
	}))
	r.Post("/projects/:id/stages/:stage_id/design-jobs", middleware.Require("services.design.manage"), make201(func(c fiber.Ctx, p *auth.Principal) (any, error) {
		id, err := idp(c)
		if err != nil {
			return nil, err
		}
		stage, err := httpx.UUIDParam(c, "stage_id")
		if err != nil {
			return nil, err
		}
		var in BrandingIn
		if err := httpx.Bind(c, &in); err != nil {
			return nil, err
		}
		return s.CreateStageJobs(c.Context(), p, id, stage, in)
	}))
	r.Get("/projects/:id/notes", projectRead, withIDOnly(func(c fiber.Ctx, p *auth.Principal, id uuid.UUID) (any, error) {
		return s.ListNotes(c.Context(), p, id)
	}))
	r.Post("/projects/:id/notes", middleware.Require("services.project.manage"), middleware.Idempotent(), func(c fiber.Ctx) error {
		id, err := idp(c)
		if err != nil {
			return err
		}
		var in NoteIn
		if err := httpx.Bind(c, &in); err != nil {
			return err
		}
		out, err := s.AddNote(c.Context(), middleware.Principal(c), id, in)
		return httpx.Created(c, out, err)
	})
	r.Post("/projects/:id/updates", middleware.Require("services.project.manage"), withID(func(c fiber.Ctx, p *auth.Principal, id uuid.UUID, in UpdateIn) (any, error) {
		return s.SendUpdate(c.Context(), p, id, in)
	}))
	r.Post("/projects/:id/payments", middleware.RequireAny("finance.payment.receive", "services.invoice.manage"), middleware.Idempotent(), send(func(c fiber.Ctx, p *auth.Principal) (int, []byte, error) {
		id, err := idp(c)
		if err != nil {
			return 0, nil, err
		}
		var in PayIn
		if err := httpx.Bind(c, &in); err != nil {
			return 0, nil, err
		}
		return s.PayProject(c.Context(), p, id, in)
	}))

	// Documents
	docRead := middleware.RequireAny("services.document.manage", "services.client.view_all", "services.project.view_all")
	docWrite := middleware.Require("services.document.manage")
	r.Get("/client-documents", docRead, h.paged(func(c fiber.Ctx, p *auth.Principal, page httpx.Page) ([]map[string]any, int, error) {
		if err := checkQ(c, "client_id", "project_id"); err != nil {
			return nil, 0, err
		}
		return s.ListDocuments(c.Context(), p, uuidQ(c, "client_id"), uuidQ(c, "project_id"), c.Query("status"), c.Query("q"), page)
	}))
	r.Post("/client-documents", docWrite, make201(func(c fiber.Ctx, p *auth.Principal) (any, error) {
		var in DocumentIn
		if err := httpx.Bind(c, &in); err != nil {
			return nil, err
		}
		return s.CreateDocument(c.Context(), p, in)
	}))
	r.Put("/client-documents/:id", docWrite, withID(func(c fiber.Ctx, p *auth.Principal, id uuid.UUID, in DocumentPatch) (any, error) {
		return s.UpdateDocument(c.Context(), p, id, in)
	}))

	// Tasks
	taskRead := middleware.RequireAny("services.task.view_all", "services.task.manage")
	r.Get("/tasks", taskRead, h.paged(func(c fiber.Ctx, p *auth.Principal, page httpx.Page) ([]map[string]any, int, error) {
		if err := checkQ(c, "assignee_id", "project_id"); err != nil {
			return nil, 0, err
		}
		f := TaskFilter{Status: c.Query("status"), AssigneeID: uuidQ(c, "assignee_id"), ProjectID: uuidQ(c, "project_id"), From: c.Query("from"), To: c.Query("to")}
		if b := httpx.QueryBool(c, "overdue"); b != nil {
			f.Overdue = *b
		}
		if b := httpx.QueryBool(c, "open"); b != nil {
			f.Open = *b
		}
		return s.ListTasks(c.Context(), p, f, page)
	}))
	r.Post("/tasks", middleware.Require("services.task.manage"), middleware.Idempotent(), make201(func(c fiber.Ctx, p *auth.Principal) (any, error) {
		var in TaskIn
		if err := httpx.Bind(c, &in); err != nil {
			return nil, err
		}
		return s.CreateTask(c.Context(), p, in)
	}))
	r.Put("/tasks/:id", taskRead, middleware.Idempotent(), withID(func(c fiber.Ctx, p *auth.Principal, id uuid.UUID, in TaskIn) (any, error) {
		return s.UpdateTask(c.Context(), p, id, in, !p.Has("services.task.manage"))
	}))

	// Renewals
	r.Get("/renewals", middleware.Require("services.renewal.manage"), h.paged(func(c fiber.Ctx, p *auth.Principal, page httpx.Page) ([]map[string]any, int, error) {
		if err := checkQ(c, "client_id"); err != nil {
			return nil, 0, err
		}
		within := 0
		if v := c.Query("within_days"); v != "" {
			for _, ch := range v {
				if ch < '0' || ch > '9' {
					return nil, 0, httpx.BadRequest("invalid_query", "within_days must be a number")
				}
				within = within*10 + int(ch-'0')
			}
		}
		return s.ListRenewals(c.Context(), p, c.Query("status"), uuidQ(c, "client_id"), within, page)
	}))
	r.Post("/renewals", middleware.Require("services.renewal.manage"), make201(func(c fiber.Ctx, p *auth.Principal) (any, error) {
		var in RenewalIn
		if err := httpx.Bind(c, &in); err != nil {
			return nil, err
		}
		return s.CreateRenewal(c.Context(), p, in)
	}))
	r.Put("/renewals/:id", middleware.Require("services.renewal.manage"), withID(func(c fiber.Ctx, p *auth.Principal, id uuid.UUID, in RenewalPatch) (any, error) {
		return s.UpdateRenewal(c.Context(), p, id, in)
	}))
	r.Post("/renewals/:id/renew", middleware.Require("services.renewal.manage"), withIDOpt(func(c fiber.Ctx, p *auth.Principal, id uuid.UUID, in RenewIn) (any, error) {
		return s.Renew(c.Context(), p, id, in)
	}))
	r.Post("/renewals/:id/cancel", middleware.Require("services.renewal.manage"), withIDOnly(func(c fiber.Ctx, p *auth.Principal, id uuid.UUID) (any, error) {
		return s.CancelRenewal(c.Context(), p, id)
	}))
	r.Post("/renewals/:id/remind", middleware.Require("services.renewal.manage"), func(c fiber.Ctx) error {
		id, err := idp(c)
		if err != nil {
			return err
		}
		var body struct {
			Channel string `json:"channel"`
		}
		if err := httpx.BindOptional(c, &body); err != nil {
			return err
		}
		out, err := s.RemindClient(c.Context(), middleware.Principal(c), id, body.Channel)
		return httpx.OK(c, out, err)
	})

	// Quotations
	quotRead := middleware.RequireAny("services.quotation.manage", "services.quotation.draft")
	r.Get("/service-quotations", quotRead, h.paged(func(c fiber.Ctx, p *auth.Principal, page httpx.Page) ([]map[string]any, int, error) {
		if err := checkQ(c, "client_id"); err != nil {
			return nil, 0, err
		}
		return s.ListQuotations(c.Context(), p, c.Query("status"), uuidQ(c, "client_id"), c.Query("q"), page)
	}))
	r.Post("/service-quotations", quotRead, make201(func(c fiber.Ctx, p *auth.Principal) (any, error) {
		var in QuotationIn
		if err := httpx.Bind(c, &in); err != nil {
			return nil, err
		}
		return s.CreateQuotation(c.Context(), p, in)
	}))
	r.Get("/service-quotations/:id", quotRead, withIDOnly(func(c fiber.Ctx, p *auth.Principal, id uuid.UUID) (any, error) {
		return s.GetQuotation(c.Context(), p, id)
	}))
	r.Put("/service-quotations/:id", quotRead, withID(func(c fiber.Ctx, p *auth.Principal, id uuid.UUID, in QuotationIn) (any, error) {
		return s.UpdateQuotation(c.Context(), p, id, in)
	}))
	r.Post("/service-quotations/:id/send", middleware.Require("services.quotation.manage"), withIDOnly(func(c fiber.Ctx, p *auth.Principal, id uuid.UUID) (any, error) {
		return s.MoveQuotation(c.Context(), p, id, "sent")
	}))
	r.Post("/service-quotations/:id/reject", middleware.Require("services.quotation.manage"), withIDOnly(func(c fiber.Ctx, p *auth.Principal, id uuid.UUID) (any, error) {
		return s.MoveQuotation(c.Context(), p, id, "rejected")
	}))
	r.Post("/service-quotations/:id/accept", middleware.Require("services.quotation.manage"), withIDOpt(func(c fiber.Ctx, p *auth.Principal, id uuid.UUID, in AcceptIn) (any, error) {
		return s.AcceptQuotation(c.Context(), p, id, in)
	}))
	r.Get("/service-quotations/:id/pdf", quotRead, func(c fiber.Ctx) error {
		id, err := idp(c)
		if err != nil {
			return err
		}
		body, err := s.QuotationPDF(c.Context(), middleware.Principal(c), id)
		return pdfOut(c, "quotation.pdf", body, err)
	})

	// Invoices
	invRead := middleware.RequireAny("services.invoice.manage", "services.invoice.draft", "finance.debt.view")
	invDraft := middleware.RequireAny("services.invoice.manage", "services.invoice.draft")
	r.Get("/service-invoices", invRead, h.paged(func(c fiber.Ctx, p *auth.Principal, page httpx.Page) ([]map[string]any, int, error) {
		if err := checkQ(c, "client_id", "project_id"); err != nil {
			return nil, 0, err
		}
		od := httpx.QueryBool(c, "overdue")
		return s.ListInvoices(c.Context(), p, c.Query("status"), uuidQ(c, "client_id"), uuidQ(c, "project_id"), od != nil && *od, c.Query("q"), page)
	}))
	r.Post("/service-invoices", invDraft, make201(func(c fiber.Ctx, p *auth.Principal) (any, error) {
		var in InvoiceIn
		if err := httpx.Bind(c, &in); err != nil {
			return nil, err
		}
		return s.CreateInvoice(c.Context(), p, in)
	}))
	r.Get("/service-invoices/:id", invRead, withIDOnly(func(c fiber.Ctx, p *auth.Principal, id uuid.UUID) (any, error) {
		return s.GetInvoice(c.Context(), p, id)
	}))
	r.Put("/service-invoices/:id", invDraft, withID(func(c fiber.Ctx, p *auth.Principal, id uuid.UUID, in InvoiceIn) (any, error) {
		return s.UpdateInvoice(c.Context(), p, id, in)
	}))
	r.Post("/service-invoices/:id/issue", middleware.Require("services.invoice.manage"), withIDOpt(func(c fiber.Ctx, p *auth.Principal, id uuid.UUID, in struct {
		DueDate string `json:"due_date" validate:"omitempty,date"`
	}) (any, error) {
		return s.IssueInvoice(c.Context(), p, id, in.DueDate)
	}))
	r.Post("/service-invoices/:id/void", middleware.Require("services.invoice.manage"), withID(func(c fiber.Ctx, p *auth.Principal, id uuid.UUID, in reasonIn) (any, error) {
		return s.VoidInvoice(c.Context(), p, id, in.Reason)
	}))
	r.Post("/service-invoices/:id/payments", middleware.RequireAny("finance.payment.receive", "services.invoice.manage"), middleware.Idempotent(), send(func(c fiber.Ctx, p *auth.Principal) (int, []byte, error) {
		id, err := idp(c)
		if err != nil {
			return 0, nil, err
		}
		var in PayIn
		if err := httpx.Bind(c, &in); err != nil {
			return 0, nil, err
		}
		return s.PayInvoice(c.Context(), p, id, in)
	}))
	r.Get("/service-invoices/:id/pdf", invRead, func(c fiber.Ctx) error {
		id, err := idp(c)
		if err != nil {
			return err
		}
		body, err := s.InvoicePDF(c.Context(), middleware.Principal(c), id)
		return pdfOut(c, "invoice.pdf", body, err)
	})

	// Payments and costs
	payRead := middleware.RequireAny("finance.payment.view_all", "finance.payment.receive", "services.invoice.manage", "services.invoice.draft")
	r.Get("/service-payments", payRead, h.paged(func(c fiber.Ctx, p *auth.Principal, page httpx.Page) ([]map[string]any, int, error) {
		if err := checkQ(c, "client_id", "project_id", "design_job_id"); err != nil {
			return nil, 0, err
		}
		from, to, err := httpx.Range(c)
		if err != nil {
			return nil, 0, err
		}
		return s.ListPayments(c.Context(), p, uuidQ(c, "client_id"), uuidQ(c, "project_id"), uuidQ(c, "design_job_id"), from, to, page)
	}))
	r.Get("/service-payments/:id/receipt", payRead, func(c fiber.Ctx) error {
		id, err := idp(c)
		if err != nil {
			return err
		}
		format := strings.ToLower(c.Query("format"))
		switch format {
		case "", "json", "pdf":
		default:
			return httpx.BadRequest("invalid_query", "format must be json or pdf")
		}
		data, err := s.PaymentReceipt(c.Context(), middleware.Principal(c), id, format == "pdf")
		if err != nil {
			return err
		}
		if format == "pdf" {
			return export.File(c, "service-receipt-"+export.Cell(data["number"])+".pdf", "application/pdf", serviceReceiptPDF(data))
		}
		return c.JSON(httpx.Data(data))
	})
	r.Post("/service-payments/:id/void", middleware.Require("finance.payment.void"), withID(func(c fiber.Ctx, p *auth.Principal, id uuid.UUID, in reasonIn) (any, error) {
		return s.VoidPayment(c.Context(), p, id, in.Reason)
	}))
	costRead := middleware.RequireAny("services.project.view_all", "services.project.manage", "services.design.view_all", "services.design.manage", "services.contractor.manage", "services.invoice.manage")
	costWrite := middleware.RequireAny("services.invoice.manage", "services.contractor.manage", "finance.expense.submit", "finance.expense.enter")
	r.Get("/service-costs", costRead, h.paged(func(c fiber.Ctx, p *auth.Principal, page httpx.Page) ([]map[string]any, int, error) {
		if err := checkQ(c, "project_id", "design_job_id", "contractor_id"); err != nil {
			return nil, 0, err
		}
		return s.ListCosts(c.Context(), p, uuidQ(c, "project_id"), uuidQ(c, "design_job_id"), uuidQ(c, "contractor_id"), page)
	}))
	r.Post("/service-costs", costWrite, middleware.Idempotent(), send(func(c fiber.Ctx, p *auth.Principal) (int, []byte, error) {
		var in CostIn
		if err := httpx.Bind(c, &in); err != nil {
			return 0, nil, err
		}
		return s.AddCost(c.Context(), p, in)
	}))
	r.Post("/service-costs/:id/void", costWrite, withID(func(c fiber.Ctx, p *auth.Principal, id uuid.UUID, in reasonIn) (any, error) {
		return s.VoidCost(c.Context(), p, id, in.Reason)
	}))

	// Contractors
	r.Get("/contractors", middleware.Require("services.contractor.manage"), h.paged(func(c fiber.Ctx, p *auth.Principal, page httpx.Page) ([]map[string]any, int, error) {
		all := false
		if b := httpx.QueryBool(c, "all"); b != nil {
			all = *b
		}
		return s.ListContractors(c.Context(), p, c.Query("q"), all, page)
	}))
	r.Post("/contractors", middleware.Require("services.contractor.manage"), make201(func(c fiber.Ctx, p *auth.Principal) (any, error) {
		var in ContractorIn
		if err := httpx.Bind(c, &in); err != nil {
			return nil, err
		}
		return s.CreateContractor(c.Context(), p, in)
	}))
	r.Get("/contractors/:id", middleware.Require("services.contractor.manage"), withIDOnly(func(c fiber.Ctx, p *auth.Principal, id uuid.UUID) (any, error) {
		return s.GetContractor(c.Context(), p, id)
	}))
	r.Put("/contractors/:id", middleware.Require("services.contractor.manage"), withID(func(c fiber.Ctx, p *auth.Principal, id uuid.UUID, in ContractorIn) (any, error) {
		return s.UpdateContractor(c.Context(), p, id, in, nil)
	}))
	r.Post("/contractors/:id/deactivate", middleware.Require("services.contractor.manage"), withIDOnly(func(c fiber.Ctx, p *auth.Principal, id uuid.UUID) (any, error) {
		f := false
		return s.UpdateContractor(c.Context(), p, id, ContractorIn{}, &f)
	}))
	r.Post("/contractors/:id/activate", middleware.Require("services.contractor.manage"), withIDOnly(func(c fiber.Ctx, p *auth.Principal, id uuid.UUID) (any, error) {
		t := true
		return s.UpdateContractor(c.Context(), p, id, ContractorIn{}, &t)
	}))
	r.Get("/contractors/:id/statement", middleware.Require("services.contractor.manage"), func(c fiber.Ctx) error {
		id, err := idp(c)
		if err != nil {
			return err
		}
		data, err := s.ContractorStatement(c.Context(), middleware.Principal(c), id)
		if err != nil {
			return err
		}
		switch strings.ToLower(c.Query("format")) {
		case "", "json":
			return c.JSON(httpx.Data(data))
		case "pdf":
			return export.File(c, "contractor-statement.pdf", "application/pdf", contractorStatementPDF(data))
		}
		return httpx.BadRequest("invalid_query", "format must be json or pdf")
	})
	r.Post("/contractors/:id/payments", middleware.RequireAny("finance.payment.make", "services.contractor.manage"), middleware.Idempotent(), send(func(c fiber.Ctx, p *auth.Principal) (int, []byte, error) {
		id, err := idp(c)
		if err != nil {
			return 0, nil, err
		}
		var in ContractorPayIn
		if err := httpx.Bind(c, &in); err != nil {
			return 0, nil, err
		}
		return s.PayContractor(c.Context(), p, id, in)
	}))

	// Design jobs
	designRead := middleware.RequireAny("services.design.view_all", "services.design.manage")
	r.Get("/design-jobs", designRead, h.paged(func(c fiber.Ctx, p *auth.Principal, page httpx.Page) ([]map[string]any, int, error) {
		if err := checkQ(c, "designer_id", "client_id", "project_id"); err != nil {
			return nil, 0, err
		}
		od := httpx.QueryBool(c, "overdue")
		return s.ListJobs(c.Context(), p, JobFilter{Q: c.Query("q"), Status: c.Query("status"), DesignerID: uuidQ(c, "designer_id"), ClientID: uuidQ(c, "client_id"), ProjectID: uuidQ(c, "project_id"), Overdue: od != nil && *od}, page)
	}))
	r.Get("/design-jobs/board", designRead, call(func(c fiber.Ctx, p *auth.Principal) (any, error) {
		if err := checkQ(c, "designer_id"); err != nil {
			return nil, err
		}
		return s.JobBoard(c.Context(), p, uuidQ(c, "designer_id"))
	}))
	r.Post("/design-jobs", middleware.Require("services.design.manage"), make201(func(c fiber.Ctx, p *auth.Principal) (any, error) {
		var in DesignJobIn
		if err := httpx.Bind(c, &in); err != nil {
			return nil, err
		}
		return s.CreateJob(c.Context(), p, in)
	}))
	r.Get("/design-jobs/:id", designRead, withIDOnly(func(c fiber.Ctx, p *auth.Principal, id uuid.UUID) (any, error) { return s.GetJob(c.Context(), p, id) }))
	r.Put("/design-jobs/:id", middleware.Require("services.design.manage"), withID(func(c fiber.Ctx, p *auth.Principal, id uuid.UUID, in DesignJobPatch) (any, error) {
		return s.UpdateJob(c.Context(), p, id, in)
	}))
	r.Post("/design-jobs/:id/status", middleware.Require("services.design.manage"), withID(func(c fiber.Ctx, p *auth.Principal, id uuid.UUID, in struct {
		Status string `json:"status" validate:"required,oneof=in_design internal_review with_client changes_requested approved printing delivered cancelled"`
		Note   string `json:"note" validate:"max=1000"`
	}) (any, error) {
		return s.MoveJob(c.Context(), p, id, in.Status, clean(in.Note))
	}))
	r.Post("/design-jobs/:id/versions", middleware.Require("services.design.manage"), func(c fiber.Ctx) error {
		id, err := idp(c)
		if err != nil {
			return err
		}
		var in VersionIn
		if err := httpx.Bind(c, &in); err != nil {
			return err
		}
		out, err := s.AddVersion(c.Context(), middleware.Principal(c), id, in)
		return httpx.Created(c, out, err)
	})
	// POST /design-jobs/:id/versions/:version_id/send creates the approval link and queues outbound
	// delivery when configured. If a channel was explicitly requested and is unconfigured, the link
	// is still committed and HTTP 503 returns {error: {code: "channel_unavailable", ...}, data: {approval_path, ...}}.
	r.Post("/design-jobs/:id/versions/:version_id/send", middleware.Require("services.design.manage"), func(c fiber.Ctx) error {
		id, err := idp(c)
		if err != nil {
			return err
		}
		v, err := httpx.UUIDParam(c, "version_id")
		if err != nil {
			return err
		}
		var body struct {
			Channel string `json:"channel"`
		}
		if err := httpx.BindOptional(c, &body); err != nil {
			return err
		}
		out, unavail, err := s.SendForApproval(c.Context(), middleware.Principal(c), id, v, h.BaseURL, body.Channel)
		if err != nil {
			return err
		}
		if unavail {
			return c.Status(fiber.StatusServiceUnavailable).JSON(fiber.Map{
				"error": fiber.Map{
					"code":    "channel_unavailable",
					"message": "This channel is not set up. Ask an administrator to configure it.",
				},
				"data": out,
			})
		}
		return httpx.OK(c, out, nil)
	})
	r.Post("/design-jobs/:id/feedback", designRead, func(c fiber.Ctx) error {
		id, err := idp(c)
		if err != nil {
			return err
		}
		var in FeedbackIn
		if err := httpx.Bind(c, &in); err != nil {
			return err
		}
		out, err := s.AddFeedback(c.Context(), middleware.Principal(c), id, in)
		return httpx.Created(c, out, err)
	})
	r.Post("/design-jobs/:id/payments", middleware.RequireAny("finance.payment.receive", "services.invoice.manage"), middleware.Idempotent(), send(func(c fiber.Ctx, p *auth.Principal) (int, []byte, error) {
		id, err := idp(c)
		if err != nil {
			return 0, nil, err
		}
		var in PayIn
		if err := httpx.Bind(c, &in); err != nil {
			return 0, nil, err
		}
		return s.PayDesignJob(c.Context(), p, id, in)
	}))
	r.Post("/design-jobs/:id/timer/start", designRead, withIDOnly(func(c fiber.Ctx, p *auth.Principal, id uuid.UUID) (any, error) {
		return s.StartTimer(c.Context(), p, id)
	}))
	r.Post("/design-jobs/:id/timer/stop", designRead, withIDOnly(func(c fiber.Ctx, p *auth.Principal, id uuid.UUID) (any, error) {
		return s.StopTimer(c.Context(), p, id)
	}))
	r.Post("/design-jobs/:id/extra-revision-charge", middleware.Require("services.design.manage"), withID(func(c fiber.Ctx, p *auth.Principal, id uuid.UUID, in ExtraRevisionIn) (any, error) {
		return s.AddExtraRevisionCharge(c.Context(), p, id, in)
	}))
	r.Post("/design-jobs/:id/print-orders", middleware.Require("services.design.manage"), make201(func(c fiber.Ctx, p *auth.Principal) (any, error) {
		id, err := idp(c)
		if err != nil {
			return nil, err
		}
		var in PrintOrderIn
		if err := httpx.Bind(c, &in); err != nil {
			return nil, err
		}
		return s.CreatePrintOrder(c.Context(), p, id, in)
	}))
	r.Get("/print-orders", designRead, h.paged(func(c fiber.Ctx, p *auth.Principal, page httpx.Page) ([]map[string]any, int, error) {
		if err := checkQ(c, "contractor_id", "job_id"); err != nil {
			return nil, 0, err
		}
		return s.ListPrintOrders(c.Context(), p, c.Query("status"), uuidQ(c, "contractor_id"), uuidQ(c, "job_id"), page)
	}))
	r.Put("/print-orders/:id", middleware.Require("services.design.manage"), withID(func(c fiber.Ctx, p *auth.Principal, id uuid.UUID, in struct {
		Status string `json:"status" validate:"required,oneof=ready delivered cancelled"`
	}) (any, error) {
		return s.UpdatePrintOrder(c.Context(), p, id, in.Status)
	}))

	// Dashboard and reports
	r.Get("/services/dashboard", anyService, call(func(c fiber.Ctx, p *auth.Principal) (any, error) {
		return s.Dashboard(c.Context(), p)
	}))
	r.Get("/reports/projects", middleware.RequireAny("reports.operations.view", "reports.business.view"), func(c fiber.Ctx) error {
		from, to, err := httpx.Range(c)
		if err != nil {
			return err
		}
		t, err := s.ProjectsReport(c.Context(), middleware.Principal(c), from, to)
		return export.Respond(c, t, nil, err)
	})
	r.Get("/reports/design-jobs", middleware.RequireAny("reports.operations.view", "reports.business.view"), func(c fiber.Ctx) error {
		from, to, err := httpx.Range(c)
		if err != nil {
			return err
		}
		t, err := s.DesignReport(c.Context(), middleware.Principal(c), from, to)
		return export.Respond(c, t, nil, err)
	})
}

// RegisterPublic registers the client approval page routes. They need no sign-in; the link is the secret.
func (h *Handler) RegisterPublic(r fiber.Router, limit fiber.Handler) {
	s := h.Svc
	r.Get("/design-approvals/:token", limit, func(c fiber.Ctx) error {
		out, err := s.PublicApproval(c.Context(), c.Params("token"))
		return httpx.OK(c, out, err)
	})
	r.Get("/design-approvals/:token/file", limit, func(c fiber.Ctx) error {
		name, mime, rc, err := s.PublicApprovalFile(c.Context(), c.Params("token"))
		if err != nil {
			return err
		}
		defer rc.Close()
		disp := "attachment"
		if strings.HasPrefix(mime, "image/") && mime != "image/svg+xml" || mime == "application/pdf" {
			disp = "inline"
		}
		c.Set("Content-Type", mime)
		c.Set("Content-Disposition", disp+`; filename="`+strings.NewReplacer(`"`, "", "\r", "", "\n", "").Replace(name)+`"`)
		c.Set("X-Content-Type-Options", "nosniff")
		c.Set("Cache-Control", "private, no-store")
		_, err = io.Copy(c, rc)
		return err
	})
	r.Post("/design-approvals/:token/decision", limit, func(c fiber.Ctx) error {
		var in DecisionIn
		if err := httpx.Bind(c, &in); err != nil {
			return err
		}
		out, err := s.PublicDecide(c.Context(), c.Params("token"), in, c.IP(), c.Get("User-Agent"))
		return httpx.OK(c, out, err)
	})
}
