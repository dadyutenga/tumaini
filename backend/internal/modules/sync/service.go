// Package sync is the device registry, receipt-number blocks and the delta feed
// the offline cache downloads.
package sync

import (
	"context"
	"crypto/rand"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/shopspring/decimal"

	"bms/internal/kernel/audit"
	"bms/internal/kernel/numbers"
	"bms/internal/platform/auth"
	"bms/internal/platform/clock"
	"bms/internal/platform/db"
	"bms/internal/platform/httpx"
	"bms/internal/platform/setting"
)

type Service struct {
	DB    *db.DB
	Audit *audit.Service
	Clock clock.Clock
}

func New(database *db.DB, aud *audit.Service, clk clock.Clock) *Service {
	return &Service{DB: database, Audit: aud, Clock: clk}
}

type RegisterIn struct {
	Name       string    `json:"name" validate:"required,max=80"`
	LocationID uuid.UUID `json:"location_id" validate:"required"`
	Type       string    `json:"device_type" validate:"required,oneof=pos_terminal tablet browser"`
}

func (s *Service) Register(ctx context.Context, p *auth.Principal, in RegisterIn) (map[string]any, error) {
	if err := httpx.Check(in); err != nil {
		return nil, err
	}
	id := uuid.New()
	var out map[string]any
	err := s.DB.InActorTx(ctx, p.Actor(), func(ctx context.Context, tx pgx.Tx) error {
		var ok bool
		if err := tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM app.locations WHERE id = $1)`, in.LocationID).Scan(&ok); err != nil || !ok {
			return httpx.NotFound("not_found", "Location not found")
		}
		code, err := uniqueCode(ctx, tx)
		if err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `
			INSERT INTO app.devices (id, location_id, name, device_type, code, status)
			VALUES ($1, $2, $3, $4::app.device_type, $5, 'active')`,
			id, in.LocationID, strings.TrimSpace(in.Name), in.Type, code); err != nil {
			return err
		}
		if err := s.Audit.Record(ctx, tx, p, "device.registered", "devices", id, nil, map[string]any{"name": in.Name, "code": code, "location_id": in.LocationID}); err != nil {
			return err
		}
		out, err = s.one(ctx, tx, id)
		return err
	})
	return out, err
}

func (s *Service) List(ctx context.Context, p *auth.Principal) ([]map[string]any, error) {
	out := []map[string]any{}
	err := s.DB.InActorTx(ctx, p.Actor(), func(ctx context.Context, tx pgx.Tx) error {
		rows, err := tx.Query(ctx, `
			SELECT id, name::text, device_type::text, code, status::text, location_id, last_sync_at, pending_count, COALESCE(app_version, '')
			FROM app.devices ORDER BY name, id`)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			row, err := scanDevice(rows)
			if err != nil {
				return err
			}
			out = append(out, row)
		}
		return rows.Err()
	})
	return out, err
}

func (s *Service) Heartbeat(ctx context.Context, p *auth.Principal, id uuid.UUID, pending int, version string) (map[string]any, error) {
	if pending < 0 {
		pending = 0
	}
	var out map[string]any
	err := s.DB.InActorTx(ctx, p.Actor(), func(ctx context.Context, tx pgx.Tx) error {
		tag, err := tx.Exec(ctx, `
			UPDATE app.devices
			   SET last_sync_at = now(), pending_count = $2, app_version = NULLIF($3, ''), updated_at = now()
			 WHERE id = $1 AND status = 'active'`, id, pending, strings.TrimSpace(version))
		if err != nil {
			return err
		}
		if tag.RowsAffected() == 0 {
			return httpx.NotFound("not_found", "Device not found")
		}
		out, err = s.one(ctx, tx, id)
		return err
	})
	return out, err
}

func (s *Service) Deactivate(ctx context.Context, p *auth.Principal, id uuid.UUID) error {
	return s.DB.InActorTx(ctx, p.Actor(), func(ctx context.Context, tx pgx.Tx) error {
		tag, err := tx.Exec(ctx, `UPDATE app.devices SET status = 'inactive', updated_at = now() WHERE id = $1 AND status = 'active'`, id)
		if err != nil {
			return err
		}
		if tag.RowsAffected() == 0 {
			return httpx.NotFound("not_found", "Device not found")
		}
		if _, err := tx.Exec(ctx, `UPDATE app.sync_grants SET revoked_at = now() WHERE device_id = $1 AND revoked_at IS NULL`, id); err != nil {
			return err
		}
		return s.Audit.Record(ctx, tx, p, "device.deactivated", "devices", id, nil, map[string]any{"status": "inactive"})
	})
}

type BlockIn struct {
	DocType string `json:"doc_type"`
	Size    int    `json:"size"`
}

func (s *Service) Reserve(ctx context.Context, p *auth.Principal, deviceID uuid.UUID, in BlockIn) (map[string]any, error) {
	doc := in.DocType
	if doc == "" {
		doc = "sale_receipt"
	}
	if doc != "sale_receipt" && doc != "payment_receipt" {
		return nil, httpx.BadRequest("invalid_body", "Document type must be sale_receipt or payment_receipt")
	}
	size := in.Size
	var out map[string]any
	err := s.DB.InActorTx(ctx, p.Actor(), func(ctx context.Context, tx pgx.Tx) error {
		if size <= 0 {
			size = setting.Int(ctx, tx, "offline.receipt_block_size", 50)
		}
		block, voided, err := numbers.Reserve(ctx, tx, deviceID, doc, size)
		if err != nil {
			return err
		}
		if voided != nil && len(voided.Numbers) > 0 {
			if err := s.Audit.Record(ctx, tx, p, "number_block.released", "number_blocks", voided.BlockID, nil, map[string]any{"voided": voided.Numbers, "doc_type": doc}); err != nil {
				return err
			}
		}
		if err := s.Audit.Record(ctx, tx, p, "number_block.reserved", "number_blocks", block.ID, nil, map[string]any{"start": block.Start, "end": block.End, "device_id": deviceID}); err != nil {
			return err
		}
		out = blockView(block)
		return nil
	})
	return out, err
}

func (s *Service) Release(ctx context.Context, p *auth.Principal, deviceID, blockID uuid.UUID) error {
	return s.DB.InActorTx(ctx, p.Actor(), func(ctx context.Context, tx pgx.Tx) error {
		voided, err := numbers.Release(ctx, tx, deviceID, blockID)
		if err != nil {
			return err
		}
		if voided == nil {
			return httpx.NotFound("not_found", "Active number block not found")
		}
		return s.Audit.Record(ctx, tx, p, "number_block.released", "number_blocks", voided.BlockID, nil, map[string]any{"voided": voided.Numbers})
	})
}

// Changes lists records changed after the cursor, limited to what this person may see.
func (s *Service) Changes(ctx context.Context, p *auth.Principal, since int64, types []string, limit int) (map[string]any, error) {
	if limit <= 0 || limit > 500 {
		limit = 200
	}
	types = filterTypes(p, types)
	out := map[string]any{"cursor": since, "changes": []any{}}
	if len(types) == 0 {
		return out, nil
	}
	err := s.DB.InActorTx(ctx, p.Actor(), func(ctx context.Context, tx pgx.Tx) error {
		rows, err := tx.Query(ctx, `
			SELECT seq, entity_type, entity_id, location_id, deleted
			FROM app.sync_changes
			WHERE seq > $1 AND entity_type = ANY($2)
			ORDER BY seq LIMIT $3`, since, types, limit)
		if err != nil {
			return err
		}
		type changeRow struct {
			seq     int64
			typ     string
			id      uuid.UUID
			loc     *uuid.UUID
			deleted bool
		}
		var pending []changeRow
		for rows.Next() {
			var row changeRow
			if err := rows.Scan(&row.seq, &row.typ, &row.id, &row.loc, &row.deleted); err != nil {
				rows.Close()
				return err
			}
			pending = append(pending, row)
		}
		if err := rows.Err(); err != nil {
			rows.Close()
			return err
		}
		rows.Close()
		var changes []map[string]any
		var cursor int64 = since
		for _, row := range pending {
			cursor = row.seq
			item := map[string]any{"seq": row.seq, "type": row.typ, "id": row.id, "deleted": row.deleted}
			if row.loc != nil {
				item["location_id"] = *row.loc
			}
			if !row.deleted {
				rec, ok, err := s.loadRecord(ctx, tx, p, row.typ, row.id, row.loc)
				if err != nil {
					return err
				}
				if !ok {
					continue
				}
				item["record"] = rec
			}
			changes = append(changes, item)
		}
		if changes == nil {
			changes = []map[string]any{}
		}
		out["cursor"] = cursor
		out["changes"] = changes
		return nil
	})
	return out, err
}

// Bootstrap is the first full download, one page per call.
func (s *Service) Bootstrap(ctx context.Context, p *auth.Principal, types []string, after string, limit int) (map[string]any, error) {
	if limit <= 0 || limit > 500 {
		limit = 200
	}
	types = filterTypes(p, types)
	data := map[string]any{}
	var cursor int64
	err := s.DB.InActorTx(ctx, p.Actor(), func(ctx context.Context, tx pgx.Tx) error {
		if err := tx.QueryRow(ctx, `SELECT COALESCE(max(seq), 0) FROM app.sync_changes`).Scan(&cursor); err != nil {
			return err
		}
		for _, typ := range types {
			rows, next, err := s.bootstrapType(ctx, tx, p, typ, after, limit)
			if err != nil {
				return err
			}
			data[typ] = rows
			if next != "" {
				data[typ+"_next"] = next
			}
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return map[string]any{"cursor": cursor, "data": data}, nil
}

func (s *Service) bootstrapType(ctx context.Context, tx pgx.Tx, p *auth.Principal, typ, after string, limit int) ([]any, string, error) {
	var q string
	switch typ {
	case "products":
		q = `SELECT id FROM app.products WHERE ($1 = '' OR id::text > $1) AND status = 'active' ORDER BY id LIMIT $2`
	case "customers":
		q = `SELECT id FROM app.customers WHERE is_shop_customer AND archived_at IS NULL AND ($1 = '' OR id::text > $1) ORDER BY id LIMIT $2`
	case "clients":
		q = `SELECT id FROM app.customers WHERE client_status IS NOT NULL AND archived_at IS NULL AND ($1 = '' OR id::text > $1) ORDER BY id LIMIT $2`
	case "jobs":
		q = `SELECT id FROM app.projects WHERE app.can_access_business(business_unit_id) AND ($1 = '' OR id::text > $1) ORDER BY id LIMIT $2`
	case "tasks":
		q = `SELECT id FROM app.tasks WHERE ($1 = '' OR id::text > $1) ORDER BY id LIMIT $2`
	case "services":
		q = `SELECT id FROM app.services WHERE status = 'active' AND ($1 = '' OR id::text > $1) ORDER BY id LIMIT $2`
	case "stock":
		q = `SELECT product_id FROM app.stock_balances WHERE ($1 = '' OR product_id::text > $1) GROUP BY product_id ORDER BY product_id LIMIT $2`
	default:
		return []any{}, "", nil
	}
	rows, err := tx.Query(ctx, q, after, limit)
	if err != nil {
		return nil, "", err
	}
	var ids []uuid.UUID
	for rows.Next() {
		var id uuid.UUID
		if err := rows.Scan(&id); err != nil {
			rows.Close()
			return nil, "", err
		}
		ids = append(ids, id)
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return nil, "", err
	}
	rows.Close()
	var out []any
	var last string
	for _, id := range ids {
		last = id.String()
		rec, ok, err := s.loadRecord(ctx, tx, p, typ, id, nil)
		if err != nil {
			return nil, "", err
		}
		if ok {
			out = append(out, rec)
		}
	}
	if out == nil {
		out = []any{}
	}
	next := ""
	if len(ids) == limit {
		next = last
	}
	return out, next, nil
}

func (s *Service) loadRecord(ctx context.Context, tx pgx.Tx, p *auth.Principal, typ string, id uuid.UUID, loc *uuid.UUID) (any, bool, error) {
	switch typ {
	case "products":
		var name, sku, barcode, status string
		var sell, buy, avg decimal.Decimal
		var category *uuid.UUID
		var updated time.Time
		err := tx.QueryRow(ctx, `
			SELECT name::text, COALESCE(sku, ''), COALESCE(barcode, ''), selling_price, buying_price, average_cost, status::text, category_id, updated_at
			FROM app.products WHERE id = $1`, id).Scan(&name, &sku, &barcode, &sell, &buy, &avg, &status, &category, &updated)
		if err != nil {
			return nil, false, err
		}
		rec := map[string]any{"id": id, "name": name, "sku": sku, "barcode": barcode, "selling_price": sell, "status": status, "updated_at": updated, "category_id": category}
		if p.Has("shop.product.view_cost") {
			rec["buying_price"] = buy
			rec["average_cost"] = avg
		}
		return rec, true, nil
	case "customers", "clients":
		var name string
		var phone, email *string
		var shop bool
		var clientStatus *string
		var updated time.Time
		err := tx.QueryRow(ctx, `
			SELECT full_name::text, phone::text, email::text, is_shop_customer, client_status::text, updated_at
			FROM app.customers WHERE id = $1`, id).Scan(&name, &phone, &email, &shop, &clientStatus, &updated)
		if err != nil {
			return nil, false, nil
		}
		return map[string]any{"id": id, "name": name, "phone": phone, "email": email, "is_shop_customer": shop, "client_status": clientStatus, "updated_at": updated}, true, nil
	case "jobs":
		var number, title, status string
		var customer uuid.UUID
		var version int
		var updated time.Time
		err := tx.QueryRow(ctx, `
			SELECT project_no, title::text, status::text, customer_id, row_version, updated_at
			FROM app.projects WHERE id = $1 AND app.can_access_business(business_unit_id)`, id).
			Scan(&number, &title, &status, &customer, &version, &updated)
		if err != nil {
			return nil, false, nil
		}
		return map[string]any{"id": id, "number": number, "title": title, "status": status, "client_id": customer, "row_version": version, "updated_at": updated}, true, nil
	case "tasks":
		var title, status string
		var version int
		var updated time.Time
		err := tx.QueryRow(ctx, `SELECT title::text, status::text, row_version, updated_at FROM app.tasks WHERE id = $1`, id).Scan(&title, &status, &version, &updated)
		if err != nil {
			return nil, false, nil
		}
		return map[string]any{"id": id, "title": title, "status": status, "row_version": version, "updated_at": updated}, true, nil
	case "services":
		var code, name, category, status string
		var price decimal.Decimal
		err := tx.QueryRow(ctx, `SELECT code, name::text, category::text, standard_price, status::text FROM app.services WHERE id = $1`, id).Scan(&code, &name, &category, &price, &status)
		if err != nil {
			return nil, false, nil
		}
		return map[string]any{"id": id, "code": code, "name": name, "category": category, "standard_price": price, "status": status}, true, nil
	case "stock":
		q := `SELECT location_id, product_id, quantity_on_hand, updated_at FROM app.stock_balances WHERE product_id = $1`
		args := []any{id}
		if loc != nil {
			q += ` AND location_id = $2`
			args = append(args, *loc)
		}
		rows, err := tx.Query(ctx, q, args...)
		if err != nil {
			return nil, false, err
		}
		defer rows.Close()
		var list []map[string]any
		for rows.Next() {
			var location, product uuid.UUID
			var qty decimal.Decimal
			var updated time.Time
			if err := rows.Scan(&location, &product, &qty, &updated); err != nil {
				return nil, false, err
			}
			list = append(list, map[string]any{"location_id": location, "product_id": product, "quantity_on_hand": qty, "updated_at": updated})
		}
		if len(list) == 0 {
			return nil, false, rows.Err()
		}
		if loc != nil {
			return list[0], true, rows.Err()
		}
		return list, true, rows.Err()
	default:
		return nil, false, nil
	}
}

func filterTypes(p *auth.Principal, types []string) []string {
	if len(types) == 0 {
		types = []string{"products", "customers", "clients", "jobs", "tasks", "services", "stock"}
	}
	var out []string
	seen := map[string]bool{}
	for _, t := range types {
		t = strings.TrimSpace(t)
		if t == "" || seen[t] || !canRead(p, t) {
			continue
		}
		seen[t] = true
		out = append(out, t)
	}
	return out
}

func canRead(p *auth.Principal, typ string) bool {
	switch typ {
	case "products", "stock":
		return p.Has("shop.product.view") || p.Has("shop.stock.view") || p.Has("shop.sale.create")
	case "customers":
		return p.Has("shop.customer.view_all") || p.Has("shop.customer.manage")
	case "clients":
		return p.Has("services.client.view_all") || p.Has("services.client.manage")
	case "jobs":
		return p.Has("services.project.view_all") || p.Has("services.project.manage")
	case "tasks":
		return p.Has("services.task.view_all") || p.Has("services.task.manage")
	case "services":
		return p.Has("services.project.manage") || p.Has("services.catalog.manage") || p.Has("services.quotation.draft") || p.Has("services.invoice.draft")
	default:
		return false
	}
}

func (s *Service) one(ctx context.Context, tx pgx.Tx, id uuid.UUID) (map[string]any, error) {
	rows, err := tx.Query(ctx, `
		SELECT id, name::text, device_type::text, code, status::text, location_id, last_sync_at, pending_count, COALESCE(app_version, '')
		FROM app.devices WHERE id = $1`, id)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	if !rows.Next() {
		return nil, httpx.NotFound("not_found", "Device not found")
	}
	return scanDevice(rows)
}

type scanner interface{ Scan(dest ...any) error }

func scanDevice(row scanner) (map[string]any, error) {
	var id, location uuid.UUID
	var name, kind, code, status, version string
	var pending int
	var last *time.Time
	if err := row.Scan(&id, &name, &kind, &code, &status, &location, &last, &pending, &version); err != nil {
		return nil, err
	}
	out := map[string]any{"id": id, "name": name, "device_type": kind, "code": code, "status": status, "location_id": location, "pending_count": pending, "app_version": version}
	if last != nil {
		out["last_sync_at"] = *last
	}
	return out, nil
}

func blockView(b numbers.Block) map[string]any {
	return map[string]any{
		"id": b.ID, "device_id": b.DeviceID, "doc_type": b.DocType, "start": b.Start, "end": b.End, "next": b.Next,
		"prefix": b.Prefix, "pad_width": b.PadWidth, "status": b.Status, "device_code": b.DeviceCode,
		"fallback_prefix": b.Prefix + b.DeviceCode + "-",
	}
}

func uniqueCode(ctx context.Context, tx pgx.Tx) (string, error) {
	const alphabet = "ABCDEFGHJKLMNPQRSTUVWXYZ23456789"
	for i := 0; i < 8; i++ {
		buf := make([]byte, 6)
		if _, err := rand.Read(buf); err != nil {
			return "", err
		}
		for j := range buf {
			buf[j] = alphabet[int(buf[j])%len(alphabet)]
		}
		code := string(buf)
		var taken bool
		if err := tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM app.devices WHERE code = $1)`, code).Scan(&taken); err != nil {
			return "", err
		}
		if !taken {
			return code, nil
		}
	}
	return "", httpx.Conflict("duplicate", "Could not allocate a device code")
}
