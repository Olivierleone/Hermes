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

FROM alpine:3.25 AS runtime

RUN apk upgrade --no-cache \
    && apk add --no-cache ca-certificates curl \
    && addgroup -g 1000 hermes \
    && adduser -D -H -u 1000 -G hermes hermes \
    && mkdir -p /data /comics \
    && chown hermes:hermes /data

COPY --from=backend /out/hermes-library /usr/local/bin/hermes-library
COPY --from=backend /out/hermes-admin /usr/local/bin/hermes-admin

COPY LICENSE /usr/share/licenses/hermes/LICENSE
COPY licenses/ /usr/share/licenses/hermes/third-party/

# Verify Alpine packages against the corresponding-source inventory.
ARG TARGETARCH
RUN set -eu; \
    export LC_ALL=C; \
    awk -F: 'function emit() { if (p != "") print p "|" v "|" o "|" c "|" l; p=v=o=c=l="" } /^P:/ {p=substr($0,3)} /^V:/ {v=substr($0,3)} /^o:/ {o=substr($0,3)} /^c:/ {c=substr($0,3)} /^L:/ {l=substr($0,3)} /^$/ {emit()} END {emit()}' /lib/apk/db/installed > /tmp/alpine-unsorted.txt; \
    sort /tmp/alpine-unsorted.txt > /tmp/alpine-manifest.txt; \
    diff -u "/usr/share/licenses/hermes/third-party/alpine/${TARGETARCH}-manifest.txt" /tmp/alpine-manifest.txt; \
    rm /tmp/alpine-unsorted.txt /tmp/alpine-manifest.txt

# Distribute only the upgraded runtime filesystem.
# Superseded Alpine base layers are not included.
FROM scratch

COPY --from=runtime / /

ENV PATH=/usr/local/sbin:/usr/local/bin:/usr/sbin:/usr/bin:/sbin:/bin
ENV HERMES_ADDR=0.0.0.0:8099

WORKDIR /data
USER 1000:1000

EXPOSE 8099

HEALTHCHECK --interval=30s --timeout=5s --start-period=30s --retries=3 \
    CMD curl -fsS -H "Host: ${HERMES_PUBLIC_ORIGIN#*://}" http://127.0.0.1:8099/api/health || exit 1

ENTRYPOINT ["/usr/local/bin/hermes-library"]
CMD ["/data/hermes.db"]
