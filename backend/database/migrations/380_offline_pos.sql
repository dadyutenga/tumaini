-- =====================================================================
-- 380_offline_pos.sql — offline POS (spec §12)
--
-- Devices create the primary key. Receipt numbers are reserved in blocks.
-- An offline sale is accepted even when stock would go negative, and a
-- closed day rejects the post while keeping an approval so nothing is lost.
-- Idempotency keys last 30 days so a long offline period can still retry.
-- =====================================================================
SET search_path = app, public;

CREATE TYPE app.write_origin AS ENUM ('online', 'offline');

-- ---------- Identity columns on records a device can create ------------
ALTER TABLE app.sales
  ADD COLUMN origin app.write_origin NOT NULL DEFAULT 'online',
  ADD COLUMN client_created_at timestamptz;

ALTER TABLE app.sale_lines
  ADD COLUMN catalog_price numeric(18,2),
  ADD COLUMN price_diff boolean NOT NULL DEFAULT false;

ALTER TABLE app.customers
  ADD COLUMN origin app.write_origin NOT NULL DEFAULT 'online',
  ADD COLUMN device_id uuid REFERENCES app.devices(id),
  ADD COLUMN client_ref uuid,
  ADD COLUMN client_created_at timestamptz,
  ADD COLUMN synced_at timestamptz;
CREATE UNIQUE INDEX customers_client_ref_uq ON app.customers (client_ref) WHERE client_ref IS NOT NULL;

ALTER TABLE app.expenses
  ADD COLUMN origin app.write_origin NOT NULL DEFAULT 'online',
  ADD COLUMN device_id uuid REFERENCES app.devices(id),
  ADD COLUMN client_created_at timestamptz,
  ADD COLUMN synced_at timestamptz;

ALTER TABLE app.attendance_records
  ADD COLUMN origin app.write_origin NOT NULL DEFAULT 'online',
  ADD COLUMN device_id uuid REFERENCES app.devices(id),
  ADD COLUMN client_created_at timestamptz,
  ADD COLUMN synced_at timestamptz;

ALTER TABLE app.projects
  ADD COLUMN origin app.write_origin NOT NULL DEFAULT 'online',
  ADD COLUMN device_id uuid REFERENCES app.devices(id),
  ADD COLUMN client_ref uuid,
  ADD COLUMN client_created_at timestamptz,
  ADD COLUMN synced_at timestamptz;
CREATE UNIQUE INDEX projects_client_ref_uq ON app.projects (client_ref) WHERE client_ref IS NOT NULL;

ALTER TABLE app.tasks
  ADD COLUMN origin app.write_origin NOT NULL DEFAULT 'online',
  ADD COLUMN device_id uuid REFERENCES app.devices(id),
  ADD COLUMN client_created_at timestamptz,
  ADD COLUMN synced_at timestamptz;

ALTER TABLE app.payments_received
  ADD COLUMN origin app.write_origin NOT NULL DEFAULT 'online',
  ADD COLUMN device_id uuid REFERENCES app.devices(id),
  ADD COLUMN client_created_at timestamptz,
  ADD COLUMN synced_at timestamptz;

COMMENT ON COLUMN app.sales.client_created_at IS
  'When the device made the sale. The business date of an offline sale comes from this instant in the business timezone, not from the time it synced.';
COMMENT ON COLUMN app.sales.origin IS 'online, or offline when the sale was taken without a connection and synced later.';

-- Keys must still be here when a shop that was offline for weeks reconnects.
ALTER TABLE app.idempotency_keys ALTER COLUMN expires_at SET DEFAULT now() + interval '30 days';

-- ---------- Devices ----------------------------------------------------
ALTER TABLE app.devices
  ADD COLUMN code text,
  ADD COLUMN app_version text,
  ADD COLUMN pending_count integer NOT NULL DEFAULT 0 CHECK (pending_count >= 0);
UPDATE app.devices
   SET code = upper(substr(replace(id::text, '-', ''), 1, 6))
 WHERE code IS NULL;
ALTER TABLE app.devices ALTER COLUMN code SET NOT NULL;
CREATE UNIQUE INDEX devices_code_key ON app.devices (code);
COMMENT ON COLUMN app.devices.code IS 'Short code printed in fallback receipt numbers R-<code>-0001.';
COMMENT ON COLUMN app.devices.pending_count IS 'Unsynced outbox items last reported by the device heartbeat.';

-- ---------- Receipt number blocks --------------------------------------
CREATE TABLE app.number_blocks (
  id           uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  device_id    uuid NOT NULL REFERENCES app.devices(id),
  doc_type     app.doc_type NOT NULL,
  range_start  bigint NOT NULL CHECK (range_start >= 1),
  range_end    bigint NOT NULL CHECK (range_end >= range_start),
  next_value   bigint NOT NULL CHECK (next_value >= range_start AND next_value <= range_end + 1),
  status       text NOT NULL DEFAULT 'active' CHECK (status IN ('active', 'released', 'exhausted')),
  created_at   timestamptz NOT NULL DEFAULT now(),
  released_at  timestamptz
);
CREATE UNIQUE INDEX number_blocks_one_active
  ON app.number_blocks (device_id, doc_type) WHERE status = 'active';
CREATE INDEX number_blocks_device_idx ON app.number_blocks (device_id, doc_type);
COMMENT ON TABLE app.number_blocks IS
  'A run of document numbers a device owns. Offline sales print numbers from the block. Unused numbers are voided when the block is replaced.';

CREATE TABLE app.number_voids (
  block_id uuid NOT NULL REFERENCES app.number_blocks(id) ON DELETE CASCADE,
  n        bigint NOT NULL,
  PRIMARY KEY (block_id, n)
);
COMMENT ON TABLE app.number_voids IS 'Numbers from a replaced block that were never used. They must not be accepted later.';

-- ---------- Stock that went negative because the sale already happened --
CREATE TABLE app.stock_discrepancies (
  id          uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  product_id  uuid NOT NULL REFERENCES app.products(id),
  location_id uuid NOT NULL REFERENCES app.locations(id),
  sale_id     uuid NOT NULL REFERENCES app.sales(id),
  sale_line_id uuid REFERENCES app.sale_lines(id),
  shortfall   numeric(14,3) NOT NULL CHECK (shortfall > 0),
  created_at  timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX stock_discrepancies_sale_idx ON app.stock_discrepancies (sale_id);
COMMENT ON TABLE app.stock_discrepancies IS
  'An offline sale took more than was on hand. The movement is posted and the shortfall is recorded for the manager.';

-- A closed-day offline post is not dropped. The payload waits here with an approval.
CREATE TABLE app.offline_postponed (
  id                   uuid PRIMARY KEY,
  kind                 text NOT NULL,
  location_id          uuid NOT NULL REFERENCES app.locations(id),
  business_date        date NOT NULL,
  membership_id        uuid NOT NULL REFERENCES app.memberships(id),
  device_id            uuid REFERENCES app.devices(id),
  payload              jsonb NOT NULL,
  approval_request_id  uuid REFERENCES app.approval_requests(id),
  reason               text NOT NULL,
  created_at           timestamptz NOT NULL DEFAULT now()
);

-- Both copies of a conflicting note or status are kept here.
CREATE TABLE app.record_history (
  id             uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  entity_type    text NOT NULL,
  entity_id      uuid NOT NULL,
  kind           text NOT NULL CHECK (kind IN ('status', 'note', 'field')),
  body           text NOT NULL CHECK (length(body) <= 4000),
  row_version    integer,
  membership_id  uuid REFERENCES app.memberships(id),
  created_at     timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX record_history_entity_idx ON app.record_history (entity_type, entity_id, created_at);

-- Refresh-only grant for submitting an outbox after the access token has expired.
CREATE TABLE app.sync_grants (
  id             uuid PRIMARY KEY,
  user_id        uuid NOT NULL REFERENCES iam.users(id),
  membership_id  uuid NOT NULL REFERENCES app.memberships(id),
  session_id     uuid,
  device_id      uuid REFERENCES app.devices(id),
  expires_at     timestamptz NOT NULL,
  revoked_at     timestamptz,
  created_at     timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX sync_grants_open_idx ON app.sync_grants (membership_id) WHERE revoked_at IS NULL;

-- ---------- Delta sync -------------------------------------------------
CREATE SEQUENCE app.sync_change_seq;

CREATE TABLE app.sync_changes (
  seq          bigint PRIMARY KEY DEFAULT nextval('app.sync_change_seq'),
  entity_type  text NOT NULL,
  entity_id    uuid NOT NULL,
  location_id  uuid,
  deleted      boolean NOT NULL DEFAULT false,
  changed_at   timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX sync_changes_type_seq_idx ON app.sync_changes (entity_type, seq);

CREATE FUNCTION app.tg_sync_row() RETURNS trigger
LANGUAGE plpgsql AS $$
DECLARE
  eid uuid;
  gone boolean := TG_OP = 'DELETE';
  kind text := TG_ARGV[0];
BEGIN
  IF TG_OP = 'DELETE' THEN
    eid := OLD.id;
  ELSE
    eid := NEW.id;
    -- Nested so a column is only read on the table that has it.
    IF TG_TABLE_NAME = 'products' THEN
      IF NEW.status IS DISTINCT FROM 'active' THEN gone := true; END IF;
    ELSIF TG_TABLE_NAME = 'services' THEN
      IF NEW.status IS DISTINCT FROM 'active' THEN gone := true; END IF;
    ELSIF TG_TABLE_NAME = 'customers' THEN
      IF NEW.archived_at IS NOT NULL THEN gone := true; END IF;
    END IF;
  END IF;

  IF kind = 'party' THEN
    IF TG_OP = 'DELETE' THEN
      IF OLD.is_shop_customer THEN
        INSERT INTO app.sync_changes (entity_type, entity_id, deleted) VALUES ('customers', eid, true);
      END IF;
      IF OLD.client_status IS NOT NULL THEN
        INSERT INTO app.sync_changes (entity_type, entity_id, deleted) VALUES ('clients', eid, true);
      END IF;
    ELSE
      IF NEW.is_shop_customer THEN
        INSERT INTO app.sync_changes (entity_type, entity_id, deleted) VALUES ('customers', eid, gone);
      END IF;
      IF NEW.client_status IS NOT NULL THEN
        INSERT INTO app.sync_changes (entity_type, entity_id, deleted) VALUES ('clients', eid, gone);
      END IF;
    END IF;
    RETURN NULL;
  END IF;

  INSERT INTO app.sync_changes (entity_type, entity_id, deleted) VALUES (kind, eid, gone);
  RETURN NULL;
END $$;

CREATE TRIGGER zz_sync AFTER INSERT OR UPDATE OR DELETE ON app.products
  FOR EACH ROW EXECUTE FUNCTION app.tg_sync_row('products');
CREATE TRIGGER zz_sync AFTER INSERT OR UPDATE OR DELETE ON app.customers
  FOR EACH ROW EXECUTE FUNCTION app.tg_sync_row('party');
CREATE TRIGGER zz_sync AFTER INSERT OR UPDATE OR DELETE ON app.projects
  FOR EACH ROW EXECUTE FUNCTION app.tg_sync_row('jobs');
CREATE TRIGGER zz_sync AFTER INSERT OR UPDATE OR DELETE ON app.tasks
  FOR EACH ROW EXECUTE FUNCTION app.tg_sync_row('tasks');
CREATE TRIGGER zz_sync AFTER INSERT OR UPDATE OR DELETE ON app.services
  FOR EACH ROW EXECUTE FUNCTION app.tg_sync_row('services');

CREATE FUNCTION app.tg_sync_stock() RETURNS trigger
LANGUAGE plpgsql AS $$
BEGIN
  INSERT INTO app.sync_changes (entity_type, entity_id, location_id, deleted)
  VALUES ('stock', COALESCE(NEW.product_id, OLD.product_id), COALESCE(NEW.location_id, OLD.location_id), TG_OP = 'DELETE');
  RETURN NULL;
END $$;

CREATE TRIGGER zz_sync AFTER INSERT OR UPDATE OR DELETE ON app.stock_balances
  FOR EACH ROW EXECUTE FUNCTION app.tg_sync_stock();

-- ---------- Offline sales may take stock below zero --------------------
CREATE OR REPLACE FUNCTION app.tg_stock_movement_apply() RETURNS trigger
LANGUAGE plpgsql SECURITY DEFINER SET search_path = pg_catalog, public AS $$
DECLARE
  new_qty numeric; allow_neg boolean; total_before numeric; avg_before numeric;
  product_name text; location_name text;
  offline_sale boolean := false;
  sale uuid;
  shortfall numeric;
BEGIN
  PERFORM app.assert_day_open(NULL, NEW.location_id, NEW.business_date);

  INSERT INTO app.stock_balances AS b (location_id, product_id, quantity_on_hand)
  VALUES (NEW.location_id, NEW.product_id, 0)
  ON CONFLICT (location_id, product_id) DO NOTHING;

  IF NEW.movement_type = 'purchase_receipt'
     OR (NEW.movement_type = 'adjustment' AND NEW.quantity_delta > 0 AND NEW.unit_cost IS NOT NULL) THEN
    SELECT coalesce(sum(quantity_on_hand), 0) INTO total_before
      FROM app.stock_balances WHERE product_id = NEW.product_id;
    SELECT average_cost INTO avg_before FROM app.products
     WHERE id = NEW.product_id FOR UPDATE;
    UPDATE app.products
       SET average_cost = CASE WHEN greatest(total_before, 0) + NEW.quantity_delta = 0 THEN NEW.unit_cost
                               ELSE round((greatest(total_before, 0) * avg_before + NEW.quantity_delta * NEW.unit_cost)
                                          / (greatest(total_before, 0) + NEW.quantity_delta), 4) END,
           buying_price = CASE WHEN NEW.movement_type = 'purchase_receipt' THEN NEW.unit_cost ELSE buying_price END
     WHERE id = NEW.product_id;
  END IF;

  UPDATE app.stock_balances
     SET quantity_on_hand = quantity_on_hand + NEW.quantity_delta, updated_at = now()
   WHERE location_id = NEW.location_id AND product_id = NEW.product_id
  RETURNING quantity_on_hand INTO new_qty;

  IF new_qty < 0 THEN
    SELECT coalesce(p.allow_negative_stock, s.allow_negative_stock), p.name INTO allow_neg, product_name
      FROM app.products p CROSS JOIN app.business_settings s
     WHERE p.id = NEW.product_id;
    IF NOT coalesce(allow_neg, false) THEN
      IF NEW.movement_type = 'sale' AND NEW.sale_line_id IS NOT NULL THEN
        SELECT s.origin = 'offline', s.id INTO offline_sale, sale
          FROM app.sale_lines sl JOIN app.sales s ON s.id = sl.sale_id
         WHERE sl.id = NEW.sale_line_id;
      END IF;
      IF offline_sale THEN
        shortfall := least(-NEW.quantity_delta, -new_qty);
        INSERT INTO app.stock_discrepancies (product_id, location_id, sale_id, sale_line_id, shortfall)
        VALUES (NEW.product_id, NEW.location_id, sale, NEW.sale_line_id, shortfall);
      ELSE
        SELECT name INTO location_name FROM app.locations WHERE id = NEW.location_id;
        RAISE EXCEPTION 'Not enough stock: % at % (short by %)',
          coalesce(product_name, 'this product'), coalesce(location_name, 'this location'), trim_scale(-new_qty)
          USING ERRCODE = 'BM003';
      END IF;
    END IF;
  END IF;
  RETURN NULL;
END $$;

-- ---------- Grants for the new tables and columns ----------------------
GRANT SELECT, INSERT, UPDATE, DELETE ON
  app.number_blocks, app.number_voids, app.stock_discrepancies, app.offline_postponed,
  app.sync_grants, app.sync_changes, app.record_history
  TO bms_app;
GRANT SELECT ON
  app.number_blocks, app.number_voids, app.stock_discrepancies, app.offline_postponed,
  app.sync_grants, app.sync_changes, app.record_history
  TO bms_worker, bms_readonly;
GRANT USAGE, SELECT ON SEQUENCE app.sync_change_seq TO bms_app, bms_worker;

GRANT UPDATE (origin, client_created_at, offline_created_at, synced_at)
  ON app.sales TO bms_app, bms_worker;
GRANT UPDATE (catalog_price, price_diff) ON app.sale_lines TO bms_app, bms_worker;
GRANT UPDATE (origin, device_id, client_ref, client_created_at, synced_at)
  ON app.customers TO bms_app, bms_worker;
GRANT UPDATE (origin, device_id, client_created_at, synced_at)
  ON app.expenses TO bms_app, bms_worker;
GRANT UPDATE (origin, device_id, client_created_at, synced_at)
  ON app.attendance_records TO bms_app, bms_worker;
GRANT UPDATE (origin, device_id, client_ref, client_created_at, synced_at)
  ON app.projects TO bms_app, bms_worker;
GRANT UPDATE (origin, device_id, client_created_at, synced_at)
  ON app.tasks TO bms_app, bms_worker;
GRANT UPDATE (origin, device_id, client_created_at, synced_at)
  ON app.payments_received TO bms_app, bms_worker;
GRANT UPDATE (code, app_version, pending_count)
  ON app.devices TO bms_app, bms_worker;
