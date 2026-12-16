# Image of the Go API (also holds the migrate and admin commands).
# Built by GitHub Actions; on the server it only runs.

# ---- 1. Build: the Go toolchain, thrown away afterwards ----
FROM golang:1.27-alpine AS build
WORKDIR /src

# Dependencies first: this layer is reused as long as go.mod/go.sum don't change.
COPY go.mod go.sum ./
RUN go mod download

COPY . .
# CGO_ENABLED=0: fully static binaries, they need no system library.
# -tags timetzdata: the America/New_York time zone is built in.
# -trimpath -ldflags="-s -w": no local paths or debug symbols, smaller files.
RUN CGO_ENABLED=0 go build -tags timetzdata -trimpath -ldflags="-s -w" -o /out/api ./cmd/api \
 && CGO_ENABLED=0 go build -tags timetzdata -trimpath -ldflags="-s -w" -o /out/migrate ./cmd/migrate \
 && CGO_ENABLED=0 go build -tags timetzdata -trimpath -ldflags="-s -w" -o /out/admin ./cmd/admin

# ---- 2. Run: a minimal image (no shell, no package manager) ----
# distroless/static: only CA certificates (for SMTP over TLS) and a non-root user.
FROM gcr.io/distroless/static-debian12:nonroot
WORKDIR /app
COPY --from=build /out/ /app/
COPY migrations /app/migrations

USER nonroot:nonroot
ENV APP_ENV=production API_PORT=8081
EXPOSE 8081
ENTRYPOINT ["/app/api"]
