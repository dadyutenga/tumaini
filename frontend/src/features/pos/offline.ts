import { errorMessage } from "@/hooks/useApi";
import { api, ApiError } from "@/lib/api";
import type { Product } from "@/types";

/**
 * Offline selling. A sale made without a connection is kept on this device with an id chosen
 * here, the time it was made and the prices shown, then sent once the connection is back. The
 * server keeps that day and those prices, and the id makes sending it twice harmless.
 */

export const DRAFT_KEY = "bms-pos-draft-v1";
export const CACHE_KEY = "bms-pos-products-v1";
export const CATALOG_KEY = "bms-pos-catalog-v1";
export const QUEUE_KEY = "bms-pos-offline-queue-v1";
export const ACCOUNTS_KEY = "bms-pos-accounts-v1";
export const CUSTOMERS_KEY = "bms-pos-customers-v1";

export interface OfflineSale {
  /** The sale's id, chosen on this device; also its Idempotency-Key. Older entries have none. */
  id?: string;
  idempotencyKey: string;
  createdAt: string;
  total: number;
  payload: Record<string, unknown>;
  /** Why it has not been sent: the day was closed, or the server refused it and a person must look. */
  state?: "day_closed" | "refused";
  message?: string;
}

export function readStorage<T>(key: string, fallback: T): T {
  try {
    const raw = localStorage.getItem(key);
    return raw ? (JSON.parse(raw) as T) : fallback;
  } catch {
    return fallback;
  }
}

export function writeStorage(key: string, value: unknown) {
  try {
    localStorage.setItem(key, JSON.stringify(value));
  } catch {
    /* ignore quota errors */
  }
}

interface CartItem {
  product: Product;
  qty: string;
  serial_number?: string;
}

/** A sale to keep on this device: its own id, the time now, and the price shown for each line. */
export function offlineSale(
  base: Record<string, unknown>,
  cart: CartItem[],
  total: number,
  now = new Date(),
): OfflineSale {
  const id = crypto.randomUUID();
  return {
    id,
    idempotencyKey: id,
    createdAt: now.toISOString(),
    total,
    payload: {
      ...base,
      id,
      origin: "offline",
      client_created_at: now.toISOString(),
      items: cart.map((l) => ({
        product_id: l.product.id,
        qty: l.qty,
        unit_price: String(l.product.sell_price),
        serial_number: l.serial_number?.trim() || undefined,
      })),
    },
  };
}

/**
 * What a failed send means for a queued sale: send again later (no connection, or the server
 * failed), wait for the day to be reopened, or stop and show the reason, because sending the
 * same sale again would only be refused again.
 */
export function afterSendFailed(sale: OfflineSale, error: unknown): OfflineSale {
  if (!(error instanceof ApiError) || error.status === 0 || error.status >= 500) return sale;
  if (error.status === 401 || error.status === 408 || error.status === 429) return sale;
  if (error.status === 409 && error.code === "day_closed") {
    return { ...sale, state: "day_closed", message: error.message };
  }
  return { ...sale, state: "refused", message: errorMessage(error) };
}

interface CatalogRow {
  id: string;
  name: string;
  sku?: string;
  barcode?: string;
  selling_price: string;
  category_id?: string | null;
}

/** Every active product this person may sell, for searching and selling without a connection. */
export async function loadCatalog(): Promise<Product[]> {
  const products: Product[] = [];
  let after = "";
  for (let page = 0; page < 50; page++) {
    const res = await api.get<{ data?: { products?: CatalogRow[]; products_next?: string } }>(
      "/sync/bootstrap",
      { types: "products", limit: 500, after: after || undefined },
    );
    const body = res.data ?? (res as { products?: CatalogRow[]; products_next?: string });
    for (const row of body.products ?? []) {
      products.push({
        id: row.id,
        name: row.name,
        sku: row.sku ?? "",
        barcode: row.barcode || null,
        sell_price: row.selling_price,
        category_id: row.category_id ?? null,
        is_active: true,
      } as unknown as Product);
    }
    if (!body.products_next) break;
    after = body.products_next;
  }
  return products;
}
