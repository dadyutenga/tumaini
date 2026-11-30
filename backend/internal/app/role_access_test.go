package app_test

import (
	"context"
	"net/http"
	"slices"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/stretchr/testify/require"
)

// adminGrants is the system Admin role. It is administration, oversight, payroll
// and the owner's approval actions. The till (shop.sale.create) is not included.
var adminGrants = []string{
	"dashboard.business.view",
	"finance.account.view",
	"finance.day.reopen",
	"finance.expense.approve",
	"finance.payment.view_all",
	"finance.payment.void",
	"finance.transaction.correct",
	"hr.compensation.manage",
	"hr.compensation.view",
	"hr.employee.manage",
	"hr.employee.view",
	"hr.payroll.approve",
	"hr.payroll.manage",
	"hr.payroll.view",
	"reports.business.view",
	"reports.export",
	"security.audit.view",
	"security.backup.manage",
	"security.user.manage",
	"settings.manage",
	"shop.discount.apply",
	"shop.discount.approve",
	"shop.product.price_approve",
	"shop.return.approve",
	"shop.sale.view_all",
	"shop.sale.void",
}

func TestAdminHoldsOversightNotEveryPermission(t *testing.T) {
	e := newEnv(t, defaultNow)
	me := e.owner.call(t, http.MethodGet, "/api/v1/me", nil, "")
	require.Equal(t, 200, me.code, me.raw)
	require.Equal(t, adminGrants, permissionKeys(t, me.data["permissions"]))

	adminRole := rolePermissionKeys(t, e, "admin")
	require.Equal(t, adminGrants, adminRole)
	for _, kept := range []string{"shop.stock.manage", "shop.purchase.manage", "services.design.manage", "services.task.manage"} {
		require.NotContains(t, adminRole, kept)
		require.Contains(t, rolePermissionKeys(t, e, "manager"), kept)
	}

	// A custom role is whatever it was given.
	custom := e.owner.call(t, http.MethodPost, "/api/v1/roles", map[string]any{
		"name":        "Stock only",
		"permissions": []map[string]any{{"key": "shop.stock.manage", "scope": "all"}},
	}, "")
	require.Equal(t, 201, custom.code, custom.raw)
	require.Equal(t, []string{"shop.stock.manage"}, permissionKeysOf(t, custom.data["permissions"]))
}

func TestAdminPOSFollowsShopSaleCreate(t *testing.T) {
	e := newEnv(t, defaultNow)
	e.owner.delegate = nil
	prod := e.product(t, "Adapter", "5000", "4", "2000")
	till := e.cashAccount(t)
	deniedSale := e.owner.call(t, http.MethodPost, "/api/v1/sales", map[string]any{
		"items":    []map[string]any{{"product_id": prod, "qty": "1"}},
		"payments": []map[string]any{{"method": "cash", "money_account_id": till, "amount": "5000"}},
	}, key())
	require.Equal(t, 403, deniedSale.code, deniedSale.raw)
	require.Equal(t, 403, e.owner.call(t, http.MethodGet, "/api/v1/sales/held", nil, "").code)
	require.Equal(t, 403, e.owner.call(t, http.MethodPost, "/api/v1/stock-entries", map[string]any{
		"direction": "in", "reason": "opening",
		"items": []map[string]any{{"product_id": prod, "qty": "1", "unit_cost": "1"}},
	}, key()).code)

	require.NoError(t, e.app.DB.InGlobalTx(context.Background(), func(ctx context.Context, tx pgx.Tx) error {
		_, err := tx.Exec(ctx, `
			DELETE FROM app.role_permissions rp USING app.roles r
			WHERE rp.role_id = r.id AND r.code = 'admin' AND r.is_system
			  AND rp.permission_code = 'shop.sale.create'`)
		return err
	}))
	denied := e.owner.call(t, http.MethodGet, "/api/v1/sales/held", nil, "")
	require.Equal(t, 403, denied.code, denied.raw)

	require.NoError(t, e.app.DB.InGlobalTx(context.Background(), func(ctx context.Context, tx pgx.Tx) error {
		_, err := tx.Exec(ctx, `
			INSERT INTO app.role_permissions (role_id, permission_code)
			SELECT id, 'shop.sale.create' FROM app.roles WHERE code = 'admin' AND is_system`)
		return err
	}))
	require.Equal(t, 200, e.owner.call(t, http.MethodGet, "/api/v1/sales/held", nil, "").code)
}

func TestShopOnlyMembershipCannotCallAServicesRoute(t *testing.T) {
	e := newEnv(t, defaultNow)
	role := e.owner.call(t, http.MethodPost, "/api/v1/roles", map[string]any{
		"name": "Shop counter",
		"permissions": []map[string]any{
			{"key": "services.client.manage", "scope": "all"},
			{"key": "shop.sale.create", "scope": "all"},
		},
	}, "")
	require.Equal(t, 201, role.code, role.raw)
	shop, _ := staffWith(t, e, str(role.data["id"]), map[string]any{
		"business_units": []string{"A"},
	}, e.branch)
	denied := shop.call(t, http.MethodGet, "/api/v1/clients", nil, "")
	require.Equal(t, 403, denied.code, denied.raw)
	require.Equal(t, 200, shop.call(t, http.MethodGet, "/api/v1/sales/held", nil, "").code)
}

func TestAdminCannotOpenPersonalWorkOrNarrowTheBusiness(t *testing.T) {
	e := newEnv(t, defaultNow)
	e.owner.delegate = nil
	e.owner.unit = "A"
	narrowed := e.owner.call(t, http.MethodGet, "/api/v1/dashboard", nil, "")
	require.Equal(t, 403, narrowed.code, narrowed.raw)
	require.Equal(t, "business_forbidden", errCode(narrowed.body))
	e.owner.unit = ""
	shop := e.owner.call(t, http.MethodGet, "/api/v1/reports/profit-loss?business=shop", nil, "")
	require.Equal(t, 403, shop.code, shop.raw)
	require.Equal(t, "business_forbidden", errCode(shop.body))
	for _, path := range []string{
		"/api/v1/dashboard/me", "/api/v1/me/employee", "/api/v1/me/attendance",
		"/api/v1/me/leave", "/api/v1/me/loans", "/api/v1/me/payslips", "/api/v1/me/payments",
	} {
		res := e.owner.call(t, http.MethodGet, path, nil, "")
		require.Equal(t, 403, res.code, path+" "+res.raw)
		require.Equal(t, "not_personal", errCode(res.body), path)
	}
	require.Equal(t, 200, e.owner.call(t, http.MethodGet, "/api/v1/me", nil, "").code)
	e.owner.unit = "all"
	both := e.owner.call(t, http.MethodGet, "/api/v1/dashboard?period=month&business=all", nil, "")
	require.Equal(t, 200, both.code, both.raw)
}

func TestUnlinkedAdminAndEmployeeWithoutLoginStayValid(t *testing.T) {
	e := newEnv(t, defaultNow)
	me := e.owner.call(t, http.MethodGet, "/api/v1/me", nil, "")
	require.Equal(t, 200, me.code, me.raw)
	user, _ := me.data["user"].(map[string]any)
	require.Equal(t, "admin", str(user["role_slug"]))
	require.Nil(t, user["employee_id"], "setup does not create an employee for the admin")

	phone := uniquePhone()
	emp := e.owner.call(t, http.MethodPost, "/api/v1/employees", map[string]any{
		"name": "No Login", "phone": phone,
	}, "")
	require.Equal(t, 201, emp.code, emp.raw)
	require.Nil(t, emp.data["user_id"])
	code, _, _ := raw(t, e.app.Fiber, http.MethodPost, "/api/v1/auth/login", map[string]any{
		"identifier": phone, "password": "not-a-login-1",
	}, nil)
	require.Equal(t, 401, code, "an employee without a login cannot sign in")

	list := e.owner.call(t, http.MethodGet, "/api/v1/employees?per_page=100", nil, "")
	require.Equal(t, 200, list.code, list.raw)
	for _, row := range asList(list.body["data"]) {
		require.NotEqual(t, str(user["id"]), str(row["user_id"]))
	}
}

func permissionKeys(t *testing.T, raw any) []string {
	t.Helper()
	obj, ok := raw.(map[string]any)
	require.True(t, ok)
	keys := make([]string, 0, len(obj))
	for k := range obj {
		keys = append(keys, k)
	}
	slices.Sort(keys)
	return keys
}

func permissionKeysOf(t *testing.T, raw any) []string {
	t.Helper()
	keys := []string{}
	for _, row := range asList(raw) {
		keys = append(keys, str(row["key"]))
	}
	slices.Sort(keys)
	return keys
}

func rolePermissionKeys(t *testing.T, e *env, slug string) []string {
	t.Helper()
	res := e.owner.call(t, http.MethodGet, "/api/v1/roles/"+e.roleID(t, slug), nil, "")
	require.Equal(t, 200, res.code, res.raw)
	return permissionKeysOf(t, res.data["permissions"])
}
