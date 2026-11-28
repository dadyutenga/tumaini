# Tumaini BMS

Business management system for one business with one or more branches: shop sales, stock, purchasing, services and design jobs, money, staff and payroll. The interface is in English and Swahili.

## Layout

```
backend/    Go API (Fiber v3, PostgreSQL 16)          see backend/README.md
frontend/   React app (Vite, TypeScript, Tailwind)    see frontend/README.md
deploy/     production Compose file, server, backup and restore scripts
scripts/    tools run from your own machine (server provisioning)
docs/       deployment, backups, API and specification; start at docs/README.md
.github/    CI and deployment workflows
```

## Run it locally

You need Go (version in `backend/go.mod`), Node 24 or newer and PostgreSQL 16.

1. Set up the database and start the API: [backend/README.md](backend/README.md#run-it-locally).
2. Start the frontend: [frontend/README.md](frontend/README.md).
3. Open <http://localhost:5173/setup> and complete the one-time setup. It creates the business and its Admin account.

## Branches and releases

There are two branches: `dev`, where work lands, and `main`, the release line.

**Every push to `main` deploys to production.** To release:

```bash
git switch main && git pull --ff-only && git merge --no-ff dev && git push
git switch dev
```

CI runs on pushes to `dev` and on pull requests. See [docs/deployment.md](docs/deployment.md).
