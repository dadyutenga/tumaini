// Package offline holds the rules that apply when a write was made without a connection.
package offline

import (
	"context"
	"encoding/json"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"bms/internal/kernel/approval"
	"bms/internal/platform/auth"
	"bms/internal/platform/httpx"
)

// Closed reports the closing id when that business day is closed at the location.
func Closed(ctx context.Context, tx pgx.Tx, location uuid.UUID, date string) (uuid.UUID, bool, error) {
	var id uuid.UUID
	err := tx.QueryRow(ctx, `
		SELECT id FROM app.day_closings
		 WHERE location_id = $1 AND business_date = $2::date AND status = 'closed'`, location, date).Scan(&id)
	if errors.Is(err, pgx.ErrNoRows) {
		return uuid.Nil, false, nil
	}
	if err != nil {
		return uuid.Nil, false, err
	}
	return id, true, nil
}

// Postpone keeps an offline write that arrived after the day was closed and files a day_reopen
// approval so an Admin can reopen the day or post the write to the next open day.
func Postpone(ctx context.Context, tx pgx.Tx, ap *approval.Service, p *auth.Principal, location uuid.UUID, date, kind string, clientID uuid.UUID, payload any, device *uuid.UUID) (uuid.UUID, error) {
	closingID, ok, err := Closed(ctx, tx, location, date)
	if err != nil || !ok {
		if !ok {
			return uuid.Nil, httpx.Conflict("day_closed", "This business day is closed")
		}
		return uuid.Nil, err
	}
	raw, err := json.Marshal(payload)
	if err != nil {
		return uuid.Nil, err
	}
	reason := "Offline " + kind + " " + clientID.String() + " was made on a closed day"
	var approvalID uuid.UUID
	err = tx.QueryRow(ctx, `
		SELECT id FROM app.approval_requests
		 WHERE approval_type = 'day_reopen' AND day_closing_id = $1 AND reason = $2 AND status = 'pending'`,
		closingID, reason).Scan(&approvalID)
	if err != nil {
		approvalID, err = ap.Request(ctx, tx, p, approval.Input{
			BranchID: &location, Kind: "day_reopen", SubjectType: "day_closing", SubjectID: closingID,
			Summary: reason,
		})
		if err != nil {
			return uuid.Nil, err
		}
	}
	_, err = tx.Exec(ctx, `
		INSERT INTO app.offline_postponed (id, kind, location_id, business_date, membership_id, device_id, payload, approval_request_id, reason)
		VALUES ($1, $2, $3, $4::date, $5, $6, $7, $8, 'day_closed')
		ON CONFLICT (id) DO NOTHING`,
		clientID, kind, location, date, p.MembershipID, device, raw, approvalID)
	return approvalID, err
}

// ConflictBody is the JSON envelope a sync client classifies as Needs attention.
func ConflictBody(code, message string, extra map[string]any) map[string]any {
	err := map[string]any{"code": code, "message": message}
	for k, v := range extra {
		err[k] = v
	}
	return map[string]any{"error": err}
}
