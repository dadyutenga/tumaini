-- The Admin does not work the till. Point of sale stays with shop.sale.create,
-- which Manager and Staff already hold. Existing businesses lose it here.
SET search_path = app, public;
SET LOCAL row_security = off;

CREATE OR REPLACE FUNCTION app.admin_permission_codes() RETURNS SETOF text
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
    'shop.sale.view_all',
    'shop.sale.void'
  ]::text[])
$$;

DELETE FROM app.role_permissions rp
 USING app.roles r
 WHERE rp.role_id = r.id
   AND r.code = 'admin'
   AND r.is_system
   AND rp.permission_code = 'shop.sale.create';
