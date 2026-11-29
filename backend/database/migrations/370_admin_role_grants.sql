-- =====================================================================
-- 370_admin_role_grants.sql — The system Admin role is not every permission.
--
-- Administration, oversight, the POS sale, payroll (only the owner sees
-- salaries), and the approval / day-reopen actions the checklist gives the
-- owner. Day-to-day stock, purchasing, services tasks and design stay on
-- Manager, Staff and any custom role. Those roles are not touched.
-- =====================================================================
SET search_path = app, public;
SET LOCAL row_security = off;

-- One list, used for businesses that already exist and for the next setup.
CREATE FUNCTION app.admin_permission_codes() RETURNS SETOF text
LANGUAGE sql IMMUTABLE AS $$
  SELECT unnest(ARRAY[
    'dashboard.business.view',
    'finance.account.view',
    'finance.day.reopen',
    'finance.expense.approve',
    'finance.payment.view_all',
    'finance.payment.void',
    'finance.transaction.correct',
    'hr.compensation.manage',
    'hr.compensation.view',
    'hr.employee.manage',
    'hr.employee.view',
    'hr.payroll.approve',
    'hr.payroll.manage',
    'hr.payroll.view',
    'reports.business.view',
    'reports.export',
    'security.audit.view',
    'security.backup.manage',
    'security.user.manage',
    'settings.manage',
    'shop.discount.apply',
    'shop.discount.approve',
    'shop.product.price_approve',
    'shop.return.approve',
    'shop.sale.create',
    'shop.sale.view_all',
    'shop.sale.void'
  ]::text[])
$$;
COMMENT ON FUNCTION app.admin_permission_codes() IS
  'The system Admin role. Not a second permission catalogue: every code is already in app.permissions.';
REVOKE ALL ON FUNCTION app.admin_permission_codes() FROM PUBLIC;

DO $$
DECLARE missing text;
BEGIN
  SELECT string_agg(c, ', ' ORDER BY c) INTO missing
    FROM app.admin_permission_codes() c
   WHERE NOT EXISTS (SELECT 1 FROM app.permissions p WHERE p.code = c);
  IF missing IS NOT NULL THEN
    RAISE EXCEPTION 'admin grant uses unknown permission codes: %', missing;
  END IF;

  -- Drop only the extras on the system Admin role. Kept grants stay put.
  DELETE FROM app.role_permissions rp
   USING app.roles r
   WHERE rp.role_id = r.id
     AND r.code = 'admin'
     AND r.is_system
     AND rp.permission_code NOT IN (SELECT app.admin_permission_codes());

  INSERT INTO app.role_permissions (role_id, permission_code)
  SELECT r.id, c
    FROM app.roles r
    CROSS JOIN app.admin_permission_codes() c
   WHERE r.code = 'admin' AND r.is_system
  ON CONFLICT DO NOTHING;
END $$;

-- New businesses get the same Admin grant. Manager and Staff are unchanged.
CREATE OR REPLACE FUNCTION app.provision_business(
  p_name text, p_owner_user uuid, p_phone text, p_email text, p_currency text, p_timezone text)
RETURNS TABLE (membership_id uuid, location_id uuid)
LANGUAGE plpgsql SECURITY DEFINER SET search_path = pg_catalog, public AS $$
#variable_conflict use_column
DECLARE
  bu_a uuid; loc uuid; r_admin uuid; r_mgr uuid; r_staff uuid; m uuid;
BEGIN
  -- First-run setup creates an administrator without signing in, so it must never run on a business
  -- that already has people.
  IF EXISTS (SELECT 1 FROM app.memberships) THEN
    RAISE EXCEPTION 'setup has already been completed' USING ERRCODE = 'unique_violation';
  END IF;
  INSERT INTO app.business_profile (name, default_currency, timezone)
  VALUES (p_name, coalesce(nullif(p_currency, ''), 'TZS')::app.currency,
          coalesce(nullif(p_timezone, ''), 'Africa/Dar_es_Salaam'));
  INSERT INTO app.business_settings (business_name, phone, email, currency)
  VALUES (p_name, nullif(p_phone, '')::app.phone_e164, nullif(p_email, '')::app.email,
          coalesce(nullif(p_currency, ''), 'TZS')::app.currency);

  INSERT INTO app.business_units (code, name, kind) VALUES ('A', 'Shop', 'retail_shop') RETURNING id INTO bu_a;
  INSERT INTO app.business_units (code, name, kind) VALUES ('B', 'Services', 'professional_services');
  INSERT INTO app.locations (business_unit_id, name, kind, is_default)
  VALUES (bu_a, 'Main shop', 'shop', true) RETURNING id INTO loc;

  INSERT INTO app.roles (code, name, is_system, rank) VALUES ('admin', 'Admin', true, 100) RETURNING id INTO r_admin;
  INSERT INTO app.roles (code, name, is_system, rank) VALUES ('manager', 'Manager', true, 60) RETURNING id INTO r_mgr;
  INSERT INTO app.roles (code, name, is_system, rank) VALUES ('staff', 'Staff', true, 20) RETURNING id INTO r_staff;

  -- Admin: administration, oversight, POS, payroll and the owner approvals. Not every permission.
  INSERT INTO app.role_permissions (role_id, permission_code)
  SELECT r_admin, c FROM app.admin_permission_codes() c;
  -- Manager: spec §2A defaults.
  INSERT INTO app.role_permissions (role_id, permission_code)
  SELECT r_mgr, code FROM app.permissions WHERE code IN (
    'dashboard.operations.view', 'shop.sale.create', 'shop.sale.view_all', 'shop.sale.request_void',
    'shop.discount.apply', 'shop.discount.approve', 'shop.return.create', 'shop.return.approve',
    'shop.product.view', 'shop.product.view_cost', 'shop.product.manage', 'shop.stock.view', 'shop.stock.manage',
    'shop.customer.view_all', 'shop.customer.manage', 'shop.supplier.manage', 'shop.purchase.manage',
    'services.client.view_all', 'services.client.manage', 'services.project.view_all', 'services.project.manage',
    'services.project.assign', 'services.catalog.manage', 'services.quotation.manage', 'services.invoice.manage',
    'services.document.manage', 'services.price.approve', 'services.renewal.manage', 'services.contractor.manage',
    'services.design.view_all', 'services.design.manage', 'services.task.view_all', 'services.task.manage',
    'finance.payment.receive', 'finance.payment.view_all', 'finance.payment.make', 'finance.expense.enter',
    'finance.expense.submit', 'finance.expense.approve', 'finance.expense.pay', 'finance.debt.view', 'finance.day.close',
    'hr.employee.view', 'hr.attendance.manage', 'hr.leave.approve', 'reports.operations.view', 'reports.export');
  -- Staff: sell, view shared customers/clients, register jobs, own work.
  INSERT INTO app.role_permissions (role_id, permission_code)
  SELECT r_staff, code FROM app.permissions WHERE code IN (
    'shop.sale.create', 'shop.discount.apply', 'shop.return.create', 'shop.product.view',
    'shop.customer.view_all', 'shop.customer.manage',
    'services.client.view_all', 'services.client.manage', 'services.project.manage',
    'services.quotation.draft', 'services.invoice.draft',
    'services.document.manage', 'services.design.manage', 'services.task.manage',
    'finance.payment.receive', 'finance.expense.submit');

  -- Safe provisional limits (A-09): until the Admin sets them, staff discounts
  -- always need approval and Manager approvals of money escalate to the Admin.
  INSERT INTO app.authority_limits (role_id, limit_code, limit_value) VALUES
    (r_staff, 'sale_discount_pct', 0),
    (r_mgr,   'sale_discount_pct', 0),
    (r_mgr,   'discount_approve_pct', 0),
    (r_mgr,   'refund_approve_amount', 0),
    (r_mgr,   'expense_approve_amount', 0),
    (r_mgr,   'price_change_approve_pct', 0);

  INSERT INTO app.memberships (user_id, status, default_location_id, joined_at)
  VALUES (p_owner_user, 'active', loc, now()) RETURNING id INTO m;
  INSERT INTO app.membership_roles (membership_id, role_id) VALUES (m, r_admin);

  INSERT INTO app.document_sequences (doc_type, prefix) VALUES
    ('sale_receipt', 'R-'), ('payment_receipt', 'RC-'), ('sale_return', 'RT-'), ('invoice', 'INV-'),
    ('quotation', 'Q-'), ('project', 'PRJ-'), ('design_job', 'DJ-'), ('purchase', 'PO-'),
    ('goods_receipt', 'GRN-'), ('stock_adjustment', 'ADJ-'), ('stock_transfer', 'TRF-'),
    ('expense', 'EXP-'), ('payment_made', 'PM-'), ('account_transfer', 'AT-'), ('payslip', 'PS-'),
    ('contractor_bill', 'CB-'), ('employee', 'EMP-');

  INSERT INTO app.notification_rules (notification_type)
  SELECT nt FROM unnest(enum_range(NULL::app.notification_type)) nt;

  PERFORM audit.log_event('business.setup', 'business_profile', NULL, 'success', NULL,
                          jsonb_build_object('name', p_name), 'system');
  RETURN QUERY SELECT m, loc;
END $$;
