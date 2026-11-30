package app_test

import (
	"net/http"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/require"
)

func TestOfflineSaleIsIdempotent(t *testing.T) {
	e := newEnv(t, defaultNow)
	cash := e.cashAccount(t)
	product := e.product(t, "Cable", "5000", "20", "2000")
	saleID := uuid.NewString()
	body := map[string]any{
		"id": saleID, "origin": "offline", "client_created_at": "2026-11-15T20:00:00Z",
		"items":    []map[string]any{{"product_id": product, "qty": "1", "unit_price": "5000"}},
		"payments": []map[string]any{{"method": "cash", "money_account_id": cash, "amount": "5000"}},
	}
	var first result
	for i := 0; i < 3; i++ {
		res := e.owner.call(t, http.MethodPost, "/api/v1/sales", body, saleID)
		require.Contains(t, []int{200, 201}, res.code, res.raw)
		if i == 0 {
			first = res
		} else {
			require.JSONEq(t, first.raw, res.raw)
		}
	}
	require.Equal(t, "2026-11-15", str(first.data["business_date"]), first.raw)
	list := e.owner.call(t, http.MethodGet, "/api/v1/sales", nil, "")
	require.Equal(t, 200, list.code, list.raw)
	require.EqualValues(t, 1, list.body["meta"].(map[string]any)["total"])
}

func TestOfflineCustomerThenCreditSale(t *testing.T) {
	e := newEnv(t, defaultNow)
	custID := uuid.NewString()
	saleID := uuid.NewString()
	cust := e.owner.call(t, http.MethodPost, "/api/v1/customers", map[string]any{
		"id": custID, "name": "Neema", "phone": uniquePhone(), "origin": "offline",
	}, custID)
	require.Equal(t, 201, cust.code, cust.raw)
	require.Equal(t, custID, str(cust.data["id"]))
	product := e.product(t, "Lock", "8000", "5", "3000")
	sale := e.owner.call(t, http.MethodPost, "/api/v1/sales", map[string]any{
		"id": saleID, "origin": "offline", "customer_id": custID,
		"items": []map[string]any{{"product_id": product, "qty": "1"}},
	}, saleID)
	require.Equal(t, 201, sale.code, sale.raw)
	require.Equal(t, custID, str(sale.data["customer_id"]))
	require.True(t, dec(sale.data["balance"]).IsPositive(), sale.raw)
}

func TestOfflineSaleAllowsNegativeStock(t *testing.T) {
	e := newEnv(t, defaultNow)
	mgr := e.manager(t)
	cash := e.cashAccount(t)
	product := e.product(t, "Bolt", "1000", "", "")
	off := e.owner.call(t, http.MethodPost, "/api/v1/sales", map[string]any{
		"id": uuid.NewString(), "origin": "offline",
		"items":    []map[string]any{{"product_id": product, "qty": "2"}},
		"payments": []map[string]any{{"method": "cash", "money_account_id": cash, "amount": "2000"}},
	}, key())
	require.Equal(t, 201, off.code, off.raw)
	require.True(t, stockQty(t, e.owner, product).Equal(decimal.NewFromInt(-2)), "offline sale posts the stock it already took")
	notes := mgr.call(t, http.MethodGet, "/api/v1/notifications", nil, "")
	require.Equal(t, 200, notes.code, notes.raw)
	require.Contains(t, notes.raw, "Stock went negative from an offline sale")
	online := e.owner.call(t, http.MethodPost, "/api/v1/sales", map[string]any{
		"items":    []map[string]any{{"product_id": product, "qty": "1"}},
		"payments": []map[string]any{{"method": "cash", "money_account_id": cash, "amount": "1000"}},
	}, key())
	require.Equal(t, 409, online.code, online.raw)
	require.Equal(t, "insufficient_stock", errCode(online.body))
}

func TestOfflineSaleIntoClosedDay(t *testing.T) {
	e := newEnv(t, defaultNow)
	cash := e.cashAccount(t)
	product := e.product(t, "Tape", "1500", "4", "500")
	closed := e.owner.call(t, http.MethodPost, "/api/v1/day-closings", map[string]any{"counted_cash": "0"}, key())
	require.Contains(t, []int{200, 201}, closed.code, closed.raw)
	sale := e.owner.call(t, http.MethodPost, "/api/v1/sales", map[string]any{
		"id": uuid.NewString(), "origin": "offline", "client_created_at": defaultNow.Format(time.RFC3339),
		"items":    []map[string]any{{"product_id": product, "qty": "1"}},
		"payments": []map[string]any{{"method": "cash", "money_account_id": cash, "amount": "1500"}},
	}, key())
	require.Equal(t, 409, sale.code, sale.raw)
	require.Equal(t, "day_closed", errCode(sale.body))
	approvals := e.owner.call(t, http.MethodGet, "/api/v1/approvals?status=pending", nil, "")
	require.Equal(t, 200, approvals.code, approvals.raw)
	require.Contains(t, approvals.raw, "day_reopen")
}

func TestReceiptBlockBelongsToDevice(t *testing.T) {
	e := newEnv(t, defaultNow)
	cash := e.cashAccount(t)
	product := e.product(t, "Plug", "2500", "10", "1000")
	loc := e.branch
	a := e.owner.call(t, http.MethodPost, "/api/v1/devices", map[string]any{"name": "Counter A", "location_id": loc, "device_type": "pos_terminal"}, "")
	require.Equal(t, 201, a.code, a.raw)
	b := e.owner.call(t, http.MethodPost, "/api/v1/devices", map[string]any{"name": "Counter B", "location_id": loc, "device_type": "tablet"}, "")
	require.Equal(t, 201, b.code, b.raw)
	blockA := e.owner.call(t, http.MethodPost, "/api/v1/devices/"+str(a.data["id"])+"/number-blocks", map[string]any{"doc_type": "sale_receipt", "size": 1}, key())
	require.Equal(t, 201, blockA.code, blockA.raw)
	blockB := e.owner.call(t, http.MethodPost, "/api/v1/devices/"+str(b.data["id"])+"/number-blocks", map[string]any{"doc_type": "sale_receipt", "size": 1}, key())
	require.Equal(t, 201, blockB.code, blockB.raw)
	foreign := formatReceipt(str(blockB.data["prefix"]), int(dec(blockB.data["pad_width"]).IntPart()), dec(blockB.data["start"]).IntPart())
	rejected := e.owner.call(t, http.MethodPost, "/api/v1/sales", map[string]any{
		"device_id": a.data["id"], "receipt_no": foreign,
		"items":    []map[string]any{{"product_id": product, "qty": "1"}},
		"payments": []map[string]any{{"method": "cash", "money_account_id": cash, "amount": "2500"}},
	}, key())
	require.Equal(t, 409, rejected.code, rejected.raw)
	require.Equal(t, "receipt_not_owned", errCode(rejected.body))
	own := formatReceipt(str(blockA.data["prefix"]), int(dec(blockA.data["pad_width"]).IntPart()), dec(blockA.data["start"]).IntPart())
	used := e.owner.call(t, http.MethodPost, "/api/v1/sales", map[string]any{
		"device_id": a.data["id"], "receipt_no": own,
		"items":    []map[string]any{{"product_id": product, "qty": "1"}},
		"payments": []map[string]any{{"method": "cash", "money_account_id": cash, "amount": "2500"}},
	}, key())
	require.Equal(t, 201, used.code, used.raw)
	require.Equal(t, own, str(used.data["number"]))
	fallback := "R-" + str(a.data["code"]) + "-0001"
	next := e.owner.call(t, http.MethodPost, "/api/v1/sales", map[string]any{
		"device_id": a.data["id"], "receipt_no": fallback, "origin": "offline",
		"items":    []map[string]any{{"product_id": product, "qty": "1"}},
		"payments": []map[string]any{{"method": "cash", "money_account_id": cash, "amount": "2500"}},
	}, key())
	require.Equal(t, 201, next.code, next.raw)
	require.Equal(t, fallback, str(next.data["number"]))
}

func TestSyncChangesRespectPermissions(t *testing.T) {
	e := newEnv(t, defaultNow)
	e.product(t, "Secret cost", "9000", "3", "4000")
	e.owner.call(t, http.MethodPost, "/api/v1/clients", map[string]any{"name": "Hidden client", "phone": uniquePhone()}, "")
	staff, _ := e.user(t, "staff")
	feed := staff.call(t, http.MethodGet, "/api/v1/sync/changes?since=0&types=products,customers,clients,jobs", nil, "")
	require.Equal(t, 200, feed.code, feed.raw)
	raw := feed.raw
	require.NotContains(t, raw, "buying_price")
	require.NotContains(t, raw, "average_cost")
	require.Contains(t, raw, "Secret cost")

	shopRole := e.owner.call(t, http.MethodPost, "/api/v1/roles", map[string]any{
		"name": "Shop counter", "permissions": []map[string]any{
			{"key": "shop.product.view", "scope": "all"},
			{"key": "shop.sale.create", "scope": "all"},
		},
	}, "")
	require.Equal(t, 201, shopRole.code, shopRole.raw)
	phone := uniquePhone()
	made := e.owner.call(t, http.MethodPost, "/api/v1/users", map[string]any{
		"name": "Counter", "phone": phone, "password": "counter-pass-123",
		"role_id": str(shopRole.data["id"]), "branch_ids": []string{e.branch},
	}, "")
	require.Equal(t, 201, made.code, made.raw)
	shop := &client{app: e.app.Fiber, token: login(t, e.app.Fiber, phone, "counter-pass-123"), branch: e.branch}
	limited := shop.call(t, http.MethodGet, "/api/v1/sync/changes?since=0&types=products,clients,jobs", nil, "")
	require.Equal(t, 200, limited.code, limited.raw)
	require.NotContains(t, limited.raw, "Hidden client")
	require.NotContains(t, limited.raw, `"type":"clients"`)
	require.NotContains(t, limited.raw, `"type":"jobs"`)
	require.Contains(t, limited.raw, "Secret cost")
}

func formatReceipt(prefix string, pad int, n int64) string {
	s := ""
	for x := n; x > 0; x /= 10 {
		s = string(rune('0'+x%10)) + s
	}
	if s == "" {
		s = "0"
	}
	for len(s) < pad {
		s = "0" + s
	}
	return prefix + s
}
