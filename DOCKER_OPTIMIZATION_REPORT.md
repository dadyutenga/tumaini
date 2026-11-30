# Docker optimization report

30 November 2026. This report covers:

- the two images the Deploy workflow builds: `api` from `backend/Dockerfile` and `web` from `frontend/Dockerfile`
- the production stack: `deploy/docker-compose.prod.yml` and `deploy/deploy.sh`
- the local stack: `deploy/docker-compose.yml`

The changes are in commits `bed856b` and `c7c1bea`. They reached production with release `a96180d` (Deploy run 46415182511). The Deploy for `ca47042` (run 46418653469) then built with them warm.

## Summary

- **Web image:** about 72% smaller (59.5 to 16.9 MiB unpacked) with 51 fewer OS packages. A frontend-only release now builds it in 8 s on GitHub instead of 32–35 s.
- **API image:** the image is unchanged, but rebuilds no longer redo everything:
  - Editing a test file no longer rebuilds it: 51.6 s became 1.2 s.
  - Editing one source file rebuilds in 3.5 s instead of 58.4 s on a machine that keeps its builder cache.
  - A release build on GitHub is barely faster, because GitHub starts every run with an empty compiler cache.
- **Production stack:**
  - Container logs and old release images no longer grow without limit.
  - The API and Postgres get enough time to shut down cleanly.
  - Postgres gets enough shared memory for parallel queries.
  - Browsers no longer receive `index.html` in place of a missing JavaScript file after a release.

## How it was measured

- **Machine:** an 8-core workstation with 15 GB of memory and Docker Engine 27.5.1.
- **Builder:** a BuildKit `docker-container` builder of its own, capped at 4 CPUs. GitHub's `setup-buildx-action` uses the same kind of builder.
- **Same source for both variants:** both build a clean export of commit `1467e78`. The "after" variant only replaces `backend/Dockerfile`, `backend/.dockerignore`, `frontend/Dockerfile`, `frontend/.dockerignore` and `frontend/nginx.conf` with their versions from `c7c1bea`, so the differences come from the Docker changes alone.
- **Busy machine:** the workstation was in use during the runs (load average 9–11), which makes elapsed time noisy. Every build therefore also records the CPU time the builder used, which is much less affected by other work.
- **Single runs:** each build was timed once. Builds also download base images, Go modules and npm packages over the network.
- **CI evidence:** the GitHub Deploy runs before and after the change are the most reliable measure of release build time, and are listed separately.
- **Runtime:** the images were run locally under each version's production Compose file, following `deploy.sh`'s steps: Postgres, migrations, role passwords, then the API and web containers.
- **Sizes:**
  - "Unpacked" is the container's root filesystem (`du -sx /`), roughly the disk space one copy of the image takes.
  - "Compressed" is the sum of the image's gzip layers, roughly what a pull downloads.

## 1. Initial image sizes

| Image | Unpacked | Compressed | OS packages | Layers |
|---|---|---|---|---|
| `api` | 46.4 MiB | 19.7 MiB | 17 | 4 |
| `web` | 59.5 MiB | 31.4 MiB | 72 | 13 |

## 2. Optimized image sizes

| Image | Unpacked | Compressed | OS packages | Layers |
|---|---|---|---|---|
| `api` | 46.4 MiB (no change) | 19.7 MiB (no change) | 17 | 4 |
| `web` | **16.9 MiB (−72%)** | **11.7 MiB (−63%)** | **21 (−51)** | 11 |

**`api`:** the runtime stage was already minimal. It is Alpine plus `tzdata`, a non-root user, and two static Go binaries that make up 35.4 MiB of the 46.4 MiB.

**`web`:** the saving comes from two changes:
- **Slim base:** nginx's `-slim` variant drops the njs, image-filter, XSLT and GeoIP modules and the libraries behind them. The site's configuration uses none of them.
- **One copy of the site:** the old image stored the site twice, once from `COPY` and again from a `chown -R` layer.

## 3. Initial and optimized build times

Each cell is elapsed seconds / builder CPU seconds.

| Scenario | `api` before | `api` after | `web` before | `web` after |
|---|---|---|---|---|
| Cold: empty builder | 249.3 / 489.5 ¹ | 118.9 / 232.3 | 151.4 / 142.5 | **59.9 / 60.3** |
| Rebuild, nothing changed | 1.9 / 0.6 | 2.8 / 0.6 | 4.6 / 1.0 | 3.1 / 0.5 |
| One test file changed | 51.6 / 181.9 | **1.2 / 0.5** | 25.8 / 37.9 | **2.6 / 0.4** |
| One source file changed, builder keeps its cache | 58.4 / 202.7 | **3.5 / 3.8** | 22.8 / 36.7 | **8.5 / 11.6** |
| CI-like release ² | 94.9 / 233.8 | 83.3 / 220.5 | 45.9 / 63.2 | **26.4 / 24.2** |
| Layer cache exported by a CI-like release | 302 MiB | **229 MiB (−24%)** | 202 MiB | **123 MiB (−39%)** |

¹ An outlier: the "before" cold build used twice the CPU of its own CI-like build, which compiles the same code. Treat the cold `api` row as noise. The CI-like row is the fair comparison for a full compile.
² An empty builder imports the previous build's exported layer cache, then builds after a source change. This is what the Deploy workflow does on every release.

The same image-build step on GitHub, taken from the Deploy runs:

| Release | `web` image build | `api` image build |
|---|---|---|
| Frontend-only releases before the change (`3548d53`, `b0800bf`, `497049e`) | 32 s, 35 s, 34 s | 4 s each (cached) |
| `1467e78`, before the change, both changed | 29 s | 59 s |
| `a96180d`, first build with the new Dockerfiles, so the changed steps had no cache | 32 s | 55 s |
| `ca47042`, frontend-only release after the change | **8 s** | 3 s (cached) |

## 4. Layer caching improvements

**`api` (`backend/Dockerfile`, `backend/.dockerignore`)**
- **Compiler cache in a cache mount:** the Go compiler cache moved from the build layer into a cache mount (`--mount=type=cache,target=/root/.cache/go-build`).
  - Before, every build baked the compiler cache into a layer that the next source change invalidated anyway.
  - After, a builder that keeps its cache only recompiles the changed packages: 58.4 s became 3.5 s.
  - The cache CI exports shrinks by 73 MiB.
- **Modules stay in a layer:** the module download is deliberately not a cache mount. GitHub runners start with empty cache mounts, so modules in a mount would be downloaded again on every release. In a layer, the Deploy workflow reuses them from its layer cache until `go.mod` or `go.sum` change.
- **Smaller build context:** tests (`*_test.go`), `cmd/openapi`, `cmd/seed`, documentation, `Makefile`, the Dockerfile itself and local state are no longer sent to the builder. Only `cmd/api`, `cmd/migrate`, `internal/` and `database/` feed the build, so changing anything else no longer rebuilds the image. A test-only change is now a full cache hit: 1.2 s instead of 51.6 s.
- **One build command:** one `go build` produces both binaries, instead of two sequential commands.
- **No redundant install:** the build stage no longer installs `ca-certificates`; the Go image already has them.

**`web` (`frontend/Dockerfile`, `frontend/.dockerignore`)**
- **npm cache in a cache mount:** npm's download cache is now a cache mount, so the `npm ci` layer holds only `node_modules`, not a second, packed copy of every dependency. The cache CI exports and imports shrinks by 79 MiB.
- **No repeated type check:** the image now runs `vite build` without `tsc`. Frontend CI type-checks every commit, and Deploy's verify job type-checks the release commit before the images job starts. This is most of the drop from about 34 s to 8 s per frontend release.
- **Skipped network checks:** `npm ci --no-audit --no-fund` skips two registry requests. The dependency audit already runs in CI.
- **Smaller build context:** test files, the Vitest setup, the ESLint and Prettier configuration, `scripts/`, documentation and the Dockerfile are no longer sent to the builder. A test-only change is a full cache hit: 2.6 s instead of 25.8 s.

## 5. Runtime performance findings

Measured locally under each version's production Compose file:

| | Before | After |
|---|---|---|
| Migrations on an empty database | 14.2 s | 13.8 s |
| API answering `/readyz` after start | 1.36 s | 1.39 s |
| API reported healthy by Docker | 5.79 s | **1.86 s** |
| API memory: idle / after 9,000 requests ³ | 26.6 / 28.0 MiB | 27.0 / 28.8 MiB |
| `web` memory: idle / after load | 11.7 / 12.1 MiB | **7.1 / 7.7 MiB** |
| Idle CPU, every container | about 0% | about 0% |
| `docker compose stop`, idle: api / web / postgres | 0.25 / 0.29 / 1.19 s | 0.35 / 0.35 / 1.30 s |

³ 3,000 requests each to `/`, one JavaScript bundle, and `/readyz`.

Findings and what changed:
- **Unbounded logs.** Nothing on the server limits container logs: `server-setup.sh` writes no Docker daemon defaults, and the Compose file set none.
  - Every container now keeps at most 5 files of 10 MB.
- **Old release images were never removed.** `deploy.sh` ran `docker image prune`, which only removes untagged images, but every release pulls new tagged images.
  - Each release left about 37 MiB unpacked behind: 35.4 MiB of API binaries plus the 2 MiB web bundle. There were 11 releases on 29 November alone.
  - `deploy.sh` now removes `api` and `web` images other than the current release and the previous one, which is the rollback target. Docker refuses to remove an image a container still uses, and the cleanup cannot fail a deploy.
  - Tested locally: distinct images, one of them used by a container, and a first deploy with no previous release.
- **The API was killed mid-shutdown.** After SIGTERM the API lets requests in progress finish for up to 20 s (`cmd/api/main.go`), but Docker kills a container after 10 s by default. `api` now gets `stop_grace_period: 30s`. Long reports and exports are what this protects; the idle stop above stays under a second.
- **Postgres could be killed mid-checkpoint.** It now gets `stop_grace_period: 60s` to write a clean shutdown checkpoint, instead of being killed after 10 s and replaying its write-ahead log on the next start.
- **Postgres shared memory.** Docker gives Postgres 64 MB of `/dev/shm`, which large parallel report queries can exhaust. It is now 256 MB, memory that is only used while such a query runs.
- **Faster health detection.**
  - The images' health checks use `--start-interval=1s`, so a new container is reported healthy about a second after it is ready, instead of after the first 10 s interval.
  - Compose's own API health check keeps this value, because it does not set one; Docker fills it from the image (verified locally).
  - On the server, the time from API start to "deployed" was 7.1 s before and 5.3 s on the next comparable release. That is coarse evidence: `deploy.sh` polls every 3 s, and the server's Docker version was not checked (it needs Engine 25 or later).
- **Stale pages after a release.**
  - Before, `nginx.conf` sent no `Cache-Control` header, so browsers could keep `index.html` by their own guesswork. A missing file under `/assets/` returned `index.html` with status 200. A tab left open across a release, or a stale `index.html`, then loaded HTML as JavaScript and broke the page.
  - Now `index.html` and app routes are `no-cache` (revalidated, a 304 when unchanged), the content-hashed `/assets/` files are cacheable for a year by browsers and the CDN, and a missing asset is a 404.
- **No resource limits set.**
  - Idle and light-load use is small: API about 28 MiB, web 8 MiB, Postgres about 50 MiB.
  - Without peak figures from the server, any limit would be a guess that could kill a busy container.
- **No needless background processes.** Each container runs one process tree: the Go binary, nginx with its workers, or Postgres. The API handles SIGTERM itself, so no init process is needed.

## 6. Security improvements

- **Fewer packages in `web`.** The image has 51 fewer OS packages, including libxml2, libxslt, libgd, tiff, libavif, libwebp, curl, the X11 libraries and the nginx njs, image-filter, XSLT and GeoIP modules. These are common sources of CVEs, and the site uses none of them.
- **No extra `wget`.** GNU `wget` is no longer installed; BusyBox's `wget` serves the health check.
- **Read-only site files.** The site files and the nginx configuration are now owned by root and only readable by the nginx user. Before, they were changed to belong to the user nginx runs as.
- **Smaller build contexts.** They exclude `.env*`, local data, tests and documentation, so local secrets and files cannot reach a build stage.
- **Clean scans.** The release scan settings (Trivy 0.69.3, high and critical, fixed vulnerabilities only) report 0 findings for both images, locally and in the Deploy runs for `a96180d` and `ca47042`.
- **Controlled build images.** Build stages are pinned to Alpine 3.24 (`golang:1.27-alpine3.24`, `node:24-alpine3.24`), the same digests as before. The runtime images were already pinned to a specific release.
- **Already in place and kept:**
  - Both containers run as non-root users: `api` as 65532, `web` as 101.
  - Production containers have read-only root filesystems, drop all capabilities and set `no-new-privileges`.
  - Postgres is never published, and the API and web ports listen only on 127.0.0.1.

## 7. Files modified

| File | Change |
|---|---|
| `backend/Dockerfile` | Compiler cache mount, one build command, pinned Alpine build stage, no redundant `ca-certificates`, `--start-interval` |
| `backend/.dockerignore` | Excludes tests, tools not in the image, documentation and build files |
| `frontend/Dockerfile` | npm cache mount, `vite build` without a repeated type check, slim nginx, no GNU `wget`, no `chown` layer, `--start-interval` |
| `frontend/.dockerignore` | Excludes tests, lint and format configuration, scripts and documentation |
| `frontend/nginx.conf` | Cache headers, and a 404 for missing assets |
| `deploy/docker-compose.prod.yml` | Log rotation for every service; stop grace periods for Postgres and the API; 256 MB `/dev/shm` for Postgres |
| `deploy/deploy.sh` | Removes release images older than the previous release |
| `deploy/docker-compose.yml` | Rebuilt so it works: migrations run as the superuser, a one-shot service sets the role passwords, the API logs in as `bms_api` and `bms_jobs`, the ports can be moved with `DB_PORT` and `API_PORT`, and both services share one API image |
| `deploy/postgres/init.sql` | Removed: it created roles the migrations no longer use, and only the old local Compose file read it |
| `backend/README.md` | Points to the working local Compose file |

The first deploy with these files restarted Postgres once, because its container settings changed. The container was recreated in about a second, and the data volume was kept.

## 8. Remaining optimization opportunities

1. **Build images while the tests run.**
   - The images job waits for verify-backend, about 3.5 minutes, then takes about 1.5 minutes. Building and scanning in parallel, and pushing only after both verify jobs pass, would cut about 1.5 minutes from each release.
   - Not done because it restructures the release pipeline, and the only way to test that is a production release.
2. **Keep the Go compiler cache between CI runs.**
   - GitHub runners start with empty cache mounts, so a backend release still compiles everything: about 55 s.
   - An action such as `buildkit-cache-dance` could restore the cache mount, at the cost of another third-party action in the release path.
3. **A distroless runtime for `api`.**
   - It would save about 9 MiB of the 46 MiB (11 MiB of the image is the operating system, against about 2 MiB for distroless) and remove the shell.
   - It needs a health-check command built into the Go binary to replace `wget`. Nothing else uses tools inside the `api` container: backups use the Postgres image for `tar`.
4. **Built-in time zone data.** Building with `-tags timetzdata` would let the `api` image drop the `tzdata` package, about 1 MiB.
5. **Precompress the web assets.** Shipping gzip and Brotli copies would spare the host nginx from compressing every response at its default level 1.
6. **Resource limits from real data.** Record `docker stats` on the server through a busy day before setting memory limits or `pids_limit`.
7. **Separate networks.** The web container has no need to reach Postgres, and Postgres has no need for outbound internet.
8. **Automatic base image updates.** Pin base images and actions by digest, with Dependabot or Renovate keeping them current.
9. **Docker-wide log defaults.** A log size limit in `/etc/docker/daemon.json` on the server would also cover containers started outside Compose, such as the backup tool runs.
10. **Node 20 warnings.** Every workflow run warns that `actions/checkout`, `actions/setup-node` and `actions/setup-go` target the deprecated Node 20. Move them to versions that target Node 24.
