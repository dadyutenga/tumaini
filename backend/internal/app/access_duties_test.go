package app_test

import (
	"context"
	"net/http"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/stretchr/testify/require"
)

func narrowAdmin(t *testing.T, e *env) {
	t.Helper()
	require.NoError(t, e.app.DB.InGlobalTx(context.Background(), func(ctx context.Context, tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, `
			DELETE FROM app.role_permissions rp
			 USING app.roles r
			 WHERE rp.role_id = r.id AND r.code = 'admin' AND r.is_system`); err != nil {
			return err
		}
		_, err := tx.Exec(ctx, `
			INSERT INTO app.role_permissions (role_id, permission_code)
			SELECT r.id, p.code
			  FROM app.roles r
			  JOIN app.permissions p ON p.code IN (
			    'security.user.manage', 'security.audit.view', 'security.backup.manage', 'settings.manage',
			    'hr.employee.view', 'hr.employee.manage', 'notifications.all.view',
			    'dashboard.business.view', 'reports.business.view', 'reports.export',
			    'shop.sale.create', 'shop.discount.apply',
			    'shop.sale.void', 'shop.discount.approve', 'shop.return.approve', 'shop.product.price_approve',
			    'services.price.approve', 'finance.expense.approve', 'finance.payment.void',
			    'finance.transaction.correct', 'finance.day.reopen',
			    'hr.compensation.view', 'hr.payroll.view', 'hr.payroll.approve'
			  )
			 WHERE r.code = 'admin' AND r.is_system`)
		return err
	}))
}

func TestAdminKeepsPosAndLosesStock(t *testing.T) {
	e := newEnv(t, defaultNow)
	product := e.product(t, "Charger", "5000", "4", "1000")
	cash := e.cashAccount(t)
	narrowAdmin(t, e)

	stock := e.owner.call(t, http.MethodPost, "/api/v1/stock-entries", map[string]any{
		"direction": "in", "reason": "opening",
		"items": []map[string]any{{"product_id": product, "qty": "1", "unit_cost": "1000"}},
	}, key())
	require.Equal(t, 403, stock.code, stock.raw)

	sale := e.owner.call(t, http.MethodPost, "/api/v1/sales", map[string]any{
		"items":    []map[string]any{{"product_id": product, "qty": "1"}},
		"payments": []map[string]any{{"method": "cash", "money_account_id": cash, "amount": "5000"}},
	}, key())
	require.Equal(t, 201, sale.code, sale.raw)

	me := e.owner.call(t, http.MethodGet, "/api/v1/me", nil, "")
	require.Equal(t, 200, me.code, me.raw)
	require.Equal(t, true, me.data["is_owner"])
	user, _ := me.data["user"].(map[string]any)
	require.Empty(t, user["employee_id"])
}

func TestShopOnlyCannotOpenServices(t *testing.T) {
	e := newEnv(t, defaultNow)
	shop, _ := staffWith(t, e, e.roleID(t, "staff"), map[string]any{
		"business_units": []string{"A"}, "primary_business_unit": "A",
	}, e.branch)
	shop.unit = "B"
	res := shop.call(t, http.MethodPost, "/api/v1/clients", map[string]any{
		"name": "Hidden client", "phone": uniquePhone(),
	}, "")
	require.Equal(t, 403, res.code, res.raw)
}

func TestEmployeeCanExistWithoutALogin(t *testing.T) {
	e := newEnv(t, defaultNow)
	id := employee(t, e.owner, "No Login", "300000", nil)
	got := e.owner.call(t, http.MethodGet, "/api/v1/employees/"+id, nil, "")
	require.Equal(t, 200, got.code, got.raw)
	require.Empty(t, got.data["user_id"])
}
