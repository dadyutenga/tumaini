-- The Admin role was granted every permission, so the owner saw every operational
-- screen. Administration, oversight, POS and the owner's approval actions stay.
-- Manager, Staff and any custom role are left as they are.
SET search_path = app, public;
SET LOCAL row_security = off;

DELETE FROM app.role_permissions rp
 USING app.roles r
 WHERE rp.role_id = r.id AND r.code = 'admin' AND r.is_system;

INSERT INTO app.role_permissions (role_id, permission_code)
SELECT r.id, p.code
  FROM app.roles r
  JOIN app.permissions p ON p.code IN (
    'security.user.manage',
    'security.audit.view',
    'security.backup.manage',
    'settings.manage',
    'hr.employee.view',
    'hr.employee.manage',
    'notifications.all.view',
    'dashboard.business.view',
    'reports.business.view',
    'reports.export',
    'shop.sale.create',
    'shop.discount.apply',
    'shop.sale.void',
    'shop.discount.approve',
    'shop.return.approve',
    'shop.product.price_approve',
    'services.price.approve',
    'finance.expense.approve',
    'finance.payment.void',
    'finance.transaction.correct',
    'finance.day.reopen',
    'hr.compensation.view',
    'hr.payroll.view',
    'hr.payroll.approve'
  )
 WHERE r.code = 'admin' AND r.is_system;
