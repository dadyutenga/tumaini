package app_test

import (
	"net/http"
	"net/url"
	"testing"

	"github.com/stretchr/testify/require"
)

// Adding a person with a sign-in is one step: the employee and the login are created together or
// not at all, so a refused sign-in never leaves a half-made employee behind.
func TestAddPersonWithSignIn(t *testing.T) {
	e := newEnv(t, defaultNow)
	o := e.owner
	staffRole := e.roleID(t, "staff")
	named := func(name string) int {
		t.Helper()
		res := o.call(t, http.MethodGet, "/api/v1/employees?q="+url.QueryEscape(name), nil, "")
		require.Equal(t, 200, res.code, res.raw)
		return len(asList(res.body["data"]))
	}

	// Without its own phone, the sign-in uses the employee's, and the person can sign in with it.
	phone := uniquePhone()
	made := o.call(t, http.MethodPost, "/api/v1/employees", map[string]any{
		"name": "Neema Juma", "phone": phone, "position": "Cashier",
		"login": map[string]any{"role_id": staffRole, "password": "kazi-mpya-2026"},
	}, "")
	require.Equal(t, 201, made.code, made.raw)
	signIn, ok := made.data["login"].(map[string]any)
	require.True(t, ok, made.raw)
	require.NotEmpty(t, str(signIn["id"]))
	require.NotEmpty(t, login(t, e.app.Fiber, phone, "kazi-mpya-2026"))
	detail := o.call(t, http.MethodGet, "/api/v1/employees/"+str(made.data["id"]), nil, "")
	require.Equal(t, 200, detail.code, detail.raw)
	require.NotEmpty(t, str(detail.data["user_id"]), "the employee is linked to the sign-in")

	// The sign-in's phone is already in use: the employee row was written first and is rolled back.
	dup := o.call(t, http.MethodPost, "/api/v1/employees", map[string]any{
		"name": "Second Neema", "phone": uniquePhone(),
		"login": map[string]any{"role_id": staffRole, "password": "kazi-mpya-2026", "phone": phone},
	}, "")
	require.Equal(t, 409, dup.code, dup.raw)
	require.Zero(t, named("Second Neema"))

	// A weak temporary password is refused before anything is written.
	weak := o.call(t, http.MethodPost, "/api/v1/employees", map[string]any{
		"name": "Weak Password", "phone": uniquePhone(),
		"login": map[string]any{"role_id": staffRole, "password": "short"},
	}, "")
	require.Equal(t, 400, weak.code, weak.raw)
	require.Equal(t, "weak_password", errCode(weak.body))
	require.Zero(t, named("Weak Password"))

	// Someone who manages employees but not users may add people, not give them a sign-in.
	role := o.call(t, http.MethodPost, "/api/v1/roles", map[string]any{
		"name": "HR clerk", "permissions": []map[string]any{
			{"key": "hr.employee.manage", "scope": "all"}, {"key": "hr.employee.view", "scope": "all"},
		},
	}, "")
	require.Equal(t, 201, role.code, role.raw)
	clerkPhone := uniquePhone()
	clerkUser := o.call(t, http.MethodPost, "/api/v1/users", map[string]any{
		"name": "HR clerk", "phone": clerkPhone, "password": "hr-clerk-pass-1",
		"role_id": str(role.data["id"]), "branch_ids": []string{e.branch},
	}, "")
	require.Equal(t, 201, clerkUser.code, clerkUser.raw)
	clerk := &client{app: e.app.Fiber, token: login(t, e.app.Fiber, clerkPhone, "hr-clerk-pass-1"), branch: e.branch}
	refused := clerk.call(t, http.MethodPost, "/api/v1/employees", map[string]any{
		"name": "No Login Yet", "phone": uniquePhone(),
		"login": map[string]any{"role_id": staffRole, "password": "kazi-mpya-2026"},
	}, "")
	require.Equal(t, 403, refused.code, refused.raw)
	require.Zero(t, named("No Login Yet"))
	plain := clerk.call(t, http.MethodPost, "/api/v1/employees", map[string]any{"name": "No Login Yet", "phone": uniquePhone()}, "")
	require.Equal(t, 201, plain.code, plain.raw)
}

// The Admin role is the owner's. Not even the owner gives it to a new account, to a new person's
// sign-in, or to an existing account.
func TestNobodyIsGivenTheAdminRole(t *testing.T) {
	e := newEnv(t, defaultNow)
	o := e.owner
	admin := e.roleID(t, "admin")

	user := o.call(t, http.MethodPost, "/api/v1/users", map[string]any{
		"name": "Second Admin", "phone": uniquePhone(), "password": "second-admin-1", "role_id": admin,
		"branch_ids": []string{e.branch},
	}, "")
	require.Equal(t, 403, user.code, user.raw)

	person := o.call(t, http.MethodPost, "/api/v1/employees", map[string]any{
		"name": "Admin Hopeful", "phone": uniquePhone(),
		"login": map[string]any{"role_id": admin, "password": "kazi-mpya-2026"},
	}, "")
	require.Equal(t, 403, person.code, person.raw)
	list := o.call(t, http.MethodGet, "/api/v1/employees?q="+url.QueryEscape("Admin Hopeful"), nil, "")
	require.Equal(t, 200, list.code, list.raw)
	require.Empty(t, asList(list.body["data"]))

	_, staffID := e.user(t, "staff")
	promote := o.call(t, http.MethodPut, "/api/v1/users/"+staffID, map[string]any{"role_id": admin}, "")
	require.Equal(t, 403, promote.code, promote.raw)

	// Manager and Staff are still given out as before.
	_, managerID := e.user(t, "manager")
	require.NotEmpty(t, managerID)
}
