# syntax=docker/dockerfile:1

# ---- 1. Build stage ----
FROM --platform=$BUILDPLATFORM golang:1.27-alpine AS builder

WORKDIR /src

# Cache Go modules across builds
COPY go.mod go.sum ./
RUN --mount=type=cache,target=/go/pkg/mod \
    go mod download

# Copy source code
COPY . .

ARG TARGETOS
ARG TARGETARCH

# Build a stripped, static binary with BuildKit build cache
RUN --mount=type=cache,target=/go/pkg/mod \
    --mount=type=cache,target=/root/.cache/go-build \
    CGO_ENABLED=0 GOOS=${TARGETOS:-linux} GOARCH=${TARGETARCH:-amd64} \
    go build -trimpath -ldflags="-s -w" -o /out/server ./cmd/main.go

# ---- 2. Runtime stage ----
FROM gcr.io/distroless/static-debian13:nonroot

WORKDIR /out

COPY --from=builder /out/server /out/server

EXPOSE 8080

# Exec (vector) form is required because distroless has no shell
ENTRYPOINT ["/out/server"]