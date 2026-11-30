# Build stage. The Alpine release matches the runtime image; the Go patch release floats so
# compiler security fixes arrive, and go.mod still decides the toolchain (GOTOOLCHAIN=auto).
FROM golang:1.27-alpine3.24 AS build
ENV GOTOOLCHAIN=auto CGO_ENABLED=0
WORKDIR /src
# Modules live in this layer, not in a cache mount: CI starts every release with an empty builder
# and reuses this layer from its layer cache until go.mod or go.sum change.
COPY go.mod go.sum ./
RUN go mod download
COPY . .
# The compiler cache is a cache mount, so local rebuilds only recompile changed packages and the
# cache stays out of the layer CI exports on every release.
RUN --mount=type=cache,target=/root/.cache/go-build \
    go build -trimpath -ldflags="-s -w" -o /out/ ./cmd/api ./cmd/migrate \
 && mv /out/api /out/bms

FROM alpine:3.24.4
# tzdata: the API validates DEFAULT_TIMEZONE (Africa/Dar_es_Salaam) at start-up and refuses to run without it.
RUN apk upgrade --no-cache \
 && apk add --no-cache tzdata \
 && adduser -D -u 65532 -h /app app \
 && mkdir -p /app/data && chown app:app /app/data
WORKDIR /app
COPY --from=build /out/ /app/
USER app
EXPOSE 8080
# --start-interval probes every second until the first success, so a new release is reported healthy
# about a second after it is ready instead of after the first 15 s interval. Compose's own healthcheck
# keeps this value because it does not set one.
HEALTHCHECK --interval=15s --timeout=3s --start-period=10s --start-interval=1s --retries=3 \
  CMD wget -qO- http://127.0.0.1:8080/healthz >/dev/null || exit 1
CMD ["/app/bms"]
