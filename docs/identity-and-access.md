# Identity and access

A login and an employee record are different things.

- A **user account** (`iam.users` and `app.memberships`) is someone who signs in.
- An **employee** (`app.employees`) is a workforce record. `membership_id` is optional.
- An admin does not have to be an employee. An employee does not have to have a login.
- Each account has one role. Shop, Services, or both is a separate assignment on `app.membership_business_units`.

The API checks the role's permissions and the businesses on the account. Hiding a menu is not what keeps a request out. Naming the other business on a request is rejected.

## Admin permissions

The system Admin role is not every permission. It keeps:

- Users, roles, settings, audit, backups and employee records.
- The business dashboard and business reports.
- POS (`shop.sale.create`) and applying a discount on that sale.
- The owner's approval actions: voids, refunds, price changes, expenses, payment voids, ledger corrections, reopening a closed day, and payroll.

Stock, purchasing, service tasks and design work stay with Manager and Staff. Those permissions can be added back on the Admin role from Settings, because the catalogue is editable.

Manager, Staff and any custom role are not changed by this.

## Business access

Shop is business A. Services is business B. A person may have one or both. The switcher only offers the businesses on their account, and each request is limited to those businesses. Reports, sales and other tagged records stay with the business that owns them.
