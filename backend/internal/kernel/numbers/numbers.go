// Package numbers reserves blocks of document numbers for a device and checks
// that a receipt a device submits is one it was given, or its own fallback series.
package numbers

import (
	"context"
	"fmt"
	"regexp"
	"strconv"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"bms/internal/platform/httpx"
)

// Block is a run of numbers a device may print while it is offline.
type Block struct {
	ID         uuid.UUID `json:"id"`
	DeviceID   uuid.UUID `json:"device_id"`
	DocType    string    `json:"doc_type"`
	Start      int64     `json:"start"`
	End        int64     `json:"end"`
	Next       int64     `json:"next"`
	Prefix     string    `json:"prefix"`
	PadWidth   int       `json:"pad_width"`
	Status     string    `json:"status"`
	DeviceCode string    `json:"device_code"`
}

// Voided is one unused number released when a block is replaced.
type Voided struct {
	BlockID uuid.UUID
	Numbers []int64
}

var fallbackRe = regexp.MustCompile(`^([A-Z]{1,6})-([A-Z0-9]{4,8})-(\d+)$`)

// Reserve takes the next `size` values from the document sequence and gives them to the device.
// The previous active block, if it still has unused numbers, is released and those numbers are voided.
func Reserve(ctx context.Context, tx pgx.Tx, deviceID uuid.UUID, docType string, size int) (Block, *Voided, error) {
	if size < 1 {
		size = 50
	}
	if size > 500 {
		size = 500
	}
	var code string
	var active bool
	err := tx.QueryRow(ctx, `SELECT code, status = 'active' FROM app.devices WHERE id = $1 FOR UPDATE`, deviceID).Scan(&code, &active)
	if err != nil {
		return Block{}, nil, httpx.NotFound("not_found", "Device not found")
	}
	if !active {
		return Block{}, nil, httpx.Conflict("device_inactive", "This device is switched off")
	}
	var prefix string
	var next, pad int64
	err = tx.QueryRow(ctx, `
		UPDATE app.document_sequences
		   SET next_value = next_value + $2, updated_at = now()
		 WHERE doc_type = $1::app.doc_type
		RETURNING prefix, next_value - $2, pad_width`, docType, size).Scan(&prefix, &next, &pad)
	if err != nil {
		return Block{}, nil, fmt.Errorf("reserve %s: %w", docType, err)
	}
	voided, err := releaseActive(ctx, tx, deviceID, docType)
	if err != nil {
		return Block{}, nil, err
	}
	b := Block{ID: uuid.New(), DeviceID: deviceID, DocType: docType, Start: next, End: next + int64(size) - 1, Next: next, Prefix: prefix, PadWidth: int(pad), Status: "active", DeviceCode: code}
	_, err = tx.Exec(ctx, `
		INSERT INTO app.number_blocks (id, device_id, doc_type, range_start, range_end, next_value, status)
		VALUES ($1, $2, $3::app.doc_type, $4, $5, $6, 'active')`,
		b.ID, deviceID, docType, b.Start, b.End, b.Next)
	if err != nil {
		return Block{}, nil, err
	}
	return b, voided, nil
}

// Release voids every unused number in a block and marks the block released.
func Release(ctx context.Context, tx pgx.Tx, deviceID, blockID uuid.UUID) (*Voided, error) {
	var doc string
	err := tx.QueryRow(ctx, `SELECT doc_type::text FROM app.number_blocks WHERE id = $1 AND device_id = $2 AND status = 'active' FOR UPDATE`, blockID, deviceID).Scan(&doc)
	if err != nil {
		return nil, httpx.NotFound("not_found", "Active number block not found")
	}
	return releaseActive(ctx, tx, deviceID, doc)
}

func releaseActive(ctx context.Context, tx pgx.Tx, deviceID uuid.UUID, docType string) (*Voided, error) {
	var id uuid.UUID
	var next, end int64
	err := tx.QueryRow(ctx, `
		SELECT id, next_value, range_end FROM app.number_blocks
		 WHERE device_id = $1 AND doc_type = $2::app.doc_type AND status = 'active'
		 FOR UPDATE`, deviceID, docType).Scan(&id, &next, &end)
	if err != nil {
		return nil, nil
	}
	v := &Voided{BlockID: id}
	if next <= end {
		rows, err := tx.Query(ctx, `SELECT g FROM generate_series($1::bigint, $2::bigint) AS g`, next, end)
		if err != nil {
			return nil, err
		}
		for rows.Next() {
			var n int64
			if err := rows.Scan(&n); err != nil {
				rows.Close()
				return nil, err
			}
			v.Numbers = append(v.Numbers, n)
		}
		rows.Close()
		if err := rows.Err(); err != nil {
			return nil, err
		}
		if _, err := tx.Exec(ctx, `
			INSERT INTO app.number_voids (block_id, n)
			SELECT $1, g FROM generate_series($2::bigint, $3::bigint) AS g
			ON CONFLICT DO NOTHING`, id, next, end); err != nil {
			return nil, err
		}
	}
	if _, err := tx.Exec(ctx, `UPDATE app.number_blocks SET status = 'released', released_at = now(), next_value = range_end + 1 WHERE id = $1`, id); err != nil {
		return nil, err
	}
	return v, nil
}

// Use accepts a receipt number the device printed. A number from another device's block is rejected.
// A device-prefixed number (R-CODE-0001) is accepted when CODE is this device and the number is new.
func Use(ctx context.Context, tx pgx.Tx, deviceID uuid.UUID, docType, receipt string) error {
	receipt = strings.TrimSpace(receipt)
	if receipt == "" {
		return nil
	}
	if deviceID == uuid.Nil {
		return httpx.BadRequest("device_required", "A device is required when the receipt number was chosen offline")
	}
	var code, prefix string
	var pad int
	err := tx.QueryRow(ctx, `
		SELECT d.code, s.prefix, s.pad_width
		  FROM app.devices d
		  JOIN app.document_sequences s ON s.doc_type = $2::app.doc_type
		 WHERE d.id = $1 AND d.status = 'active'`, deviceID, docType).Scan(&code, &prefix, &pad)
	if err != nil {
		return httpx.Conflict("device_inactive", "This device is not active")
	}
	if m := fallbackRe.FindStringSubmatch(receipt); m != nil && m[1]+"-" == prefix && strings.EqualFold(m[2], code) {
		taken, err := receiptTaken(ctx, tx, docType, receipt)
		if err != nil {
			return err
		}
		if taken {
			return httpx.Conflict("receipt_used", "That receipt number was already used")
		}
		return nil
	}
	if !strings.HasPrefix(receipt, prefix) {
		return httpx.Conflict("receipt_not_owned", "That receipt number does not belong to this device")
	}
	n, err := strconv.ParseInt(strings.TrimPrefix(receipt, prefix), 10, 64)
	if err != nil || n < 1 {
		return httpx.Conflict("receipt_not_owned", "That receipt number does not belong to this device")
	}
	var owner uuid.UUID
	var block uuid.UUID
	var status string
	var next int64
	err = tx.QueryRow(ctx, `
		SELECT device_id, id, status, next_value FROM app.number_blocks
		 WHERE doc_type = $1::app.doc_type AND range_start <= $2 AND range_end >= $2
		 ORDER BY created_at DESC LIMIT 1`, docType, n).Scan(&owner, &block, &status, &next)
	if err != nil {
		return httpx.Conflict("receipt_not_owned", "That receipt number was not reserved for a device")
	}
	if owner != deviceID {
		return httpx.Conflict("receipt_not_owned", "That receipt number belongs to another device")
	}
	var voided bool
	if err := tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM app.number_voids WHERE block_id = $1 AND n = $2)`, block, n).Scan(&voided); err != nil {
		return err
	}
	if voided || (status == "released" && n >= next) {
		return httpx.Conflict("receipt_void", "That receipt number was released unused")
	}
	if _, err := tx.Exec(ctx, `
		UPDATE app.number_blocks
		   SET next_value = GREATEST(next_value, $2 + 1),
		       status = CASE WHEN GREATEST(next_value, $2 + 1) > range_end THEN 'exhausted' ELSE status END
		 WHERE id = $1 AND status <> 'released'`, block, n); err != nil {
		return err
	}
	return nil
}

func receiptTaken(ctx context.Context, tx pgx.Tx, docType, receipt string) (bool, error) {
	table := "app.sales"
	col := "receipt_no"
	if docType == "payment_receipt" {
		table = "app.payments_received"
	}
	var taken bool
	err := tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM `+table+` WHERE `+col+` = $1)`, receipt).Scan(&taken)
	return taken, err
}

// Format renders a number the way the sequence would.
func Format(prefix string, pad int, n int64) string {
	s := strconv.FormatInt(n, 10)
	if pad > len(s) {
		s = strings.Repeat("0", pad-len(s)) + s
	}
	return prefix + s
}
