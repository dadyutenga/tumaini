# Identity and access

A login and an employee record are different things. What a person can do is their one role, plus which businesses they work in. The Admin role is not a bypass for every screen.

## Accounts and employees

A login is a row in `iam.users` with a seat in `app.memberships`. An employee is a row in `app.employees`. `membership_id` on the employee is optional.

- The admin created at setup is a login with the Admin role. Setup does not create an employee for them. Linking one later is optional.
- An employee does not need a login. They get one through Grant access, which is the existing flow that attaches a membership to that employee.
- The Team page shows the three states separately: accounts with no employee (including the admin), employees who have a login, and employees who do not.

## The Admin role

`app.admin_permission_codes()` is the grant for the system Admin role (`code = admin`, `is_system`). Manager, Staff and custom roles are left as they are. A later edit in Settings can add anything from the existing catalogue; there is no second permission table and no second role per person.

The Admin grant is:

- Users, roles, settings, audit and backups: `security.user.manage`, `settings.manage`, `security.audit.view`, `security.backup.manage`
- Employees, salaries and payroll: `hr.employee.view`, `hr.employee.manage`, `hr.compensation.view`, `hr.compensation.manage`, `hr.payroll.view`, `hr.payroll.manage`, `hr.payroll.approve`
- Oversight: `dashboard.business.view`, `reports.business.view`, `reports.export`, `finance.account.view` (balances, not managing the accounts)
- Sales oversight, not the till: `shop.sale.view_all`, `shop.discount.apply`, `finance.payment.view_all`. Point of sale is `shop.sale.create`, and the Admin role does not hold it, so `/pos` and `POST /sales` are refused.
- Owner approvals and reopening a day: `shop.discount.approve`, `shop.return.approve`, `shop.sale.void`, `shop.product.price_approve`, `finance.expense.approve`, `finance.payment.void`, `finance.transaction.correct`, `finance.day.reopen`

Day-to-day stock, purchasing, services tasks and design work are not in that list. They stay on Manager and Staff.

`IsOwner` means the role code is `admin`. It is used so a delegated administrator cannot outrank or lock out the admin, and so the admin can still hand out a permission from the catalogue that their own role does not hold. It does not open a record, a file, an attachment, a discount, an approval, a payslip, or another branch. Those follow `Principal.Has` and `Principal.Can` on the API, the same as every other account.

## Shop and Services

Shop versus Services is `app.membership_business_units`, not a second role. The API checks it with `X-Business-Unit` and `Principal.Units` on top of the permission. A person assigned only to the shop cannot call a services route, even if their role names a services permission. The sidebar uses the same list.

The admin is always in both businesses and cannot narrow a request to one of them. `X-Business-Unit: A` or `B`, and `?business=shop` or `services`, are refused for that account. Other people are assigned to Shop, Services, or both, and the switcher still applies to them.

Personal work is the staff home and My work: `/dashboard/me` and `/me/employee`, `/me/attendance`, `/me/leave`, `/me/loans`, `/me/payslips`, `/me/payments`. Those are refused for the Admin, including when the account is linked to an employee. Profile, sessions and login history stay available.

Dashboards follow the same rules. `dashboard.business.view` is the business dashboard, and `dashboard.operations.view` is the operations dashboard. POS is on those screens only with `shop.sale.create`. Someone who can sell or do their own jobs, and cannot view either dashboard, gets the staff home. Someone with services permissions and without `shop.sale.create` gets the services-leaning home.
