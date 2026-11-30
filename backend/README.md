# Backend

A Go modular monolith: one binary serves the REST API under `/api/v1` and runs the background jobs. PostgreSQL 16 is the only stateful dependency.

Money and quantities are exact decimals, sent as strings.

## Layout

```
cmd/api              the server
cmd/migrate          migration runner: up, status, verify
cmd/openapi          builds docs/api/openapi.yaml from base.yaml and fragments/
database/migrations  numbered .sql files, embedded in the binary (see database/README.md)
internal/app         wiring and integration tests
internal/config      environment parsing and validation
internal/kernel      services shared between modules
internal/modules     one package per business area
internal/platform    auth, database, HTTP, jobs, files, PDF and other infrastructure
```

## Run it locally

```bash
# 1. PostgreSQL 16, for example in a container (docker works the same way).
podman run -d --name bms-db -e POSTGRES_PASSWORD=postgres_dev -e POSTGRES_DB=bms \
  -p 127.0.0.1:5433:5432 postgres:16-alpine

# 2. Configuration.
cp .env.example .env        # then set JWT_SECRET
set -a; . ./.env; set +a

# 3. Schema.
go run ./cmd/migrate up

# 4. Give the API and worker roles their passwords (the ones in .env).
PGPASSWORD=postgres_dev psql -h 127.0.0.1 -p 5433 -U postgres -d bms \
  -c "ALTER ROLE bms_api LOGIN PASSWORD 'bms_api_dev'" \
  -c "ALTER ROLE bms_jobs LOGIN PASSWORD 'bms_jobs_dev'"

# 5. The server.
go run ./cmd/api
```

Check it with `GET /healthz` (the process is up) and `GET /readyz` (the database answers). `../deploy/seed-dev.sh` fills a local installation with demo users and data.

To run the same steps in containers, use `docker compose -f deploy/docker-compose.yml up --build` from the repository root. It serves the API on `127.0.0.1:8080`; set `DB_PORT` or `API_PORT` if those ports are taken.

## Database

Migrations are forward-only and checksummed, and the API never runs them itself. To undo a change, restore a backup or write a new migration.

The API connects as `bms_api`, which cannot change the schema and is subject to row-level security. Background jobs connect as `bms_jobs`.

## Configuration

Settings come from environment variables; [`.env.example`](.env.example) describes the common ones and `internal/config` is the full list. Bad values stop the server at start-up.

## Tests

Integration tests drive the real HTTP handlers against PostgreSQL. Each test copies the migrated database named by `MIGRATE_DATABASE_URL` (a superuser connection) and drops the copy afterwards. With the variables from `.env` exported:

```bash
go test -race -count=1 ./...
make cover
```

CI (`../.github/workflows/backend-ci.yml`) also checks formatting, `go vet`, known vulnerabilities and that the OpenAPI file is current.

## API documentation

`../docs/api/openapi.yaml` is generated. Edit `../docs/api/base.yaml` or `../docs/api/fragments/<module>.yaml`, then run `make openapi`. A contract test fails when the registered routes, the OpenAPI file and `../docs/spec/API reference.md` disagree.

## Background jobs

Jobs run in the API process from a PostgreSQL queue. Their names are listed in `internal/platform/jobs/jobs.go`; each module registers its own.

## Integrations

Email (`SMTP_*`), SMS (`SMS_*`), WhatsApp (`WHATSAPP_*`) and virus scanning (`CLAMD_ADDR`) are optional. Uploaded files are stored on local disk under `STORAGE_PATH`; back them up with the database.

## Production

See [../docs/deployment.md](../docs/deployment.md) and [../docs/backup-and-dr.md](../docs/backup-and-dr.md).
