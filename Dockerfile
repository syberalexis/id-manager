# syntax=docker/dockerfile:1

# --- web stage: build the React SPA -------------------------------------
FROM node:22-alpine AS web
WORKDIR /web
COPY web/package.json web/package-lock.json ./
RUN npm ci
COPY web/ ./
RUN npm run build

# --- build stage: compile the static Go binary (UI embedded) ------------
FROM golang:1.25-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY cmd ./cmd
COPY internal ./internal
COPY web/embed.go ./web/embed.go
COPY --from=web /web/dist ./web/dist
# modernc.org/sqlite is pure Go, so CGO stays off and the binary is fully static.
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/id-manager ./cmd/id-manager

# --- runtime stage ------------------------------------------------------
FROM alpine:3.20 AS runtime
RUN adduser -D -u 1001 app && mkdir -p /app/data && chown -R app:app /app
WORKDIR /app
COPY --from=build /out/id-manager /usr/local/bin/id-manager

ENV IDM_PORT=7070
EXPOSE 7070
USER app
# Default: embedded SQLite under /app/data. Set IDM_DB_URL for external Postgres/MySQL.
ENTRYPOINT ["id-manager"]
