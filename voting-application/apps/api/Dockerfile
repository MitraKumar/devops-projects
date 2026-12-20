# syntax=docker/dockerfile:1
FROM --platform=$BUILDPLATFORM golang:1.27-alpine AS builder
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download

ARG TARGETOS
ARG TARGETARCH
ENV CGO_ENABLED=0 GOOS=$TARGETOS GOARCH=$TARGETARCH

FROM builder AS build-migrations
COPY cmd/migrate ./cmd/migrate
RUN --mount=type=cache,target=/root/.cache/go-build \
    go build -trimpath -ldflags="-s -w" -o /out/migrate ./cmd/migrate

FROM builder AS build-server
COPY cmd/server ./cmd/server
COPY internal ./internal
RUN --mount=type=cache,target=/root/.cache/go-build \
    go build -trimpath -ldflags="-s -w" -o /out/server ./cmd/server

FROM gcr.io/distroless/static-debian13:nonroot AS runtime
WORKDIR /out

FROM runtime AS migrations
COPY --from=build-migrations /out/migrate .
ENTRYPOINT ["/out/migrate"]

FROM runtime AS server
COPY --from=build-server /out/server .
EXPOSE 8080
ENTRYPOINT ["/out/server"]
