import { describe, expect, it } from "vitest";
import { ApiError } from "@/lib/api";
import type { Product } from "@/types";
import { afterSendFailed, offlineSale } from "./offline";

const product = { id: "p1", sell_price: "5000" } as unknown as Product;

describe("a sale made without a connection", () => {
  it("keeps its own id, the time it was made and the price shown", () => {
    const at = new Date("2026-11-30T09:15:00Z");
    const sale = offlineSale(
      { customer_id: null, payments: [] },
      [{ product, qty: "2", serial_number: " SN1 " }],
      10000,
      at,
    );
    expect(sale.id).toMatch(/^[0-9a-f-]{36}$/);
    expect(sale.idempotencyKey).toBe(sale.id);
    expect(sale.payload).toMatchObject({
      id: sale.id,
      origin: "offline",
      client_created_at: at.toISOString(),
      items: [{ product_id: "p1", qty: "2", unit_price: "5000", serial_number: "SN1" }],
    });
  });

  it("is sent again later after a lost connection or a server failure", () => {
    const sale = offlineSale({}, [], 0);
    expect(afterSendFailed(sale, new TypeError("Failed to fetch"))).toBe(sale);
    expect(afterSendFailed(sale, new ApiError("Unavailable", 503))).toBe(sale);
    expect(afterSendFailed(sale, new ApiError("No connection", 0))).toBe(sale);
  });

  it("waits for a closed day, and stops with the reason when it is refused", () => {
    const sale = offlineSale({}, [], 0);
    expect(afterSendFailed(sale, new ApiError("Closed", 409, "day_closed")).state).toBe(
      "day_closed",
    );
    expect(
      afterSendFailed(sale, new ApiError("Not a price it had", 409, "price_not_allowed")),
    ).toMatchObject({ state: "refused", message: "Not a price it had" });
  });
});
