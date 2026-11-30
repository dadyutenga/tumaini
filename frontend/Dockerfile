FROM node:24-alpine3.24 AS build
WORKDIR /app
COPY package.json package-lock.json ./
# npm's download cache is a cache mount, so this layer holds node_modules and not a second, packed
# copy of every dependency. The dependency audit runs in CI.
RUN --mount=type=cache,target=/root/.npm npm ci --no-audit --no-fund
COPY . .
# CI type-checks this commit (npm run build) before any image is built, so the image only bundles.
RUN npx --no-install vite build

# The slim variant is nginx without the njs, image-filter, XSLT and GeoIP modules and their
# libraries (50 fewer packages); this site uses none of them. BusyBox provides wget for the health check.
FROM nginxinc/nginx-unprivileged:1.31.7-alpine3.24-slim
# Security fixes released since the base image was built; the release scan fails without them.
USER root
RUN apk upgrade --no-cache
USER nginx
# Owned by root and read-only to nginx, which only has to read them.
COPY nginx.conf /etc/nginx/conf.d/default.conf
COPY --from=build /app/dist /usr/share/nginx/html
EXPOSE 8080
HEALTHCHECK --interval=15s --timeout=3s --start-period=5s --start-interval=1s --retries=3 \
  CMD wget -qO- http://127.0.0.1:8080/ >/dev/null || exit 1
