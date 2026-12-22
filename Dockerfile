FROM node:22-bookworm-slim AS frontend

WORKDIR /build/frontend

COPY frontend/package.json frontend/package-lock.json ./
RUN npm ci

COPY frontend/ ./
RUN npm run build

FROM golang:1.27.5-bookworm AS backend

WORKDIR /build/backend

COPY backend/go.mod backend/go.sum ./
COPY backend/third_party/ ./third_party/
RUN go mod download

COPY backend/cmd/ ./cmd/
COPY backend/internal/ ./internal/

COPY --from=frontend /build/frontend/dist/ ./cmd/library/webdist/

RUN CGO_ENABLED=0 go build \
    -tags hermes_web \
    -trimpath \
    -ldflags="-s -w" \
    -o /out/hermes-library ./cmd/library

RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" \
    -o /out/hermes-admin ./cmd/admin

FROM alpine:3.25

RUN apk upgrade --no-cache \
    && apk add --no-cache ca-certificates curl \
    && addgroup -g 1000 hermes \
    && adduser -D -H -u 1000 -G hermes hermes \
    && mkdir -p /data /comics \
    && chown hermes:hermes /data

COPY --from=backend /out/hermes-library /usr/local/bin/hermes-library
COPY --from=backend /out/hermes-admin /usr/local/bin/hermes-admin

ENV HERMES_ADDR=0.0.0.0:8099

WORKDIR /data
USER 1000:1000

EXPOSE 8099

HEALTHCHECK --interval=30s --timeout=5s --start-period=30s --retries=3 \
    CMD curl -fsS -H "Host: ${HERMES_PUBLIC_ORIGIN#*://}" http://127.0.0.1:8099/api/health || exit 1

ENTRYPOINT ["/usr/local/bin/hermes-library"]
CMD ["/data/hermes.db"]
