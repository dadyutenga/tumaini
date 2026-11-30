package app_test

import (
	"context"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/stretchr/testify/require"
)

// The compliance tables of the hosted design are gone (requirements checklist X-05, owner
// decision of 30 November 2026).
func TestComplianceExtrasAreRemoved(t *testing.T) {
	e := newEnv(t, defaultNow)
	require.NoError(t, e.app.DB.InGlobalTx(context.Background(), func(ctx context.Context, tx pgx.Tx) error {
		for _, name := range []string{
			"app.access_reviews", "app.access_review_items", "app.privacy_requests",
			"app.legal_holds", "app.retention_policies",
		} {
			var exists bool
			if err := tx.QueryRow(ctx, "SELECT to_regclass($1) IS NOT NULL", name).Scan(&exists); err != nil {
				return err
			}
			require.False(t, exists, name)
		}
		return nil
	}))
}
