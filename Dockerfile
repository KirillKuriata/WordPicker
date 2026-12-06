# Stage 1: Build React + Vite frontend
FROM node:24-alpine AS client-builder
WORKDIR /app

COPY client/package.json client/package-lock.json ./client/
RUN npm --prefix client ci

COPY tsconfig.base.json ./
COPY client ./client
RUN npm --prefix client run build

# Stage 2: Build static Go backend (CGO_ENABLED=0, pure-Go SQLite)
FROM golang:alpine AS server-builder
WORKDIR /app/server

COPY server/go.mod server/go.sum ./
RUN go mod download

COPY server ./
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /app/wordpicker ./cmd/wordpicker

# Stage 3: Ultra-minimal Alpine runtime (~25 MB)
FROM alpine:3.21 AS runner
WORKDIR /app

RUN apk add --no-cache ca-certificates tzdata sqlite \
    && adduser -D -u 1000 wordpicker

ENV PORT=3000 \
    DATA_DIR=/app/data \
    STATIC_DIR=/app/client/dist \
    TRUST_PROXY=true \
    COOKIE_SECURE=auto

COPY --from=server-builder /app/wordpicker ./wordpicker
COPY --from=client-builder /app/client/dist ./client/dist

RUN mkdir -p /app/data && chown -R wordpicker:wordpicker /app/data

USER wordpicker

EXPOSE 3000

HEALTHCHECK --interval=30s --timeout=5s --start-period=5s --retries=3 \
  CMD wget -qO- http://127.0.0.1:3000/api/health >/dev/null 2>&1 || exit 1

CMD ["./wordpicker"]
