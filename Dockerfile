# Multi-stage build: compile in a full Go image, run in a tiny image.
# This keeps the final image small (~15-20MB) — important on a 4GB server.

# ---- Stage 1: build ----
FROM golang:1.25-alpine AS build

WORKDIR /src

# Copy go.mod/go.sum first and download deps. This layer is cached as long as
# dependencies don't change, so rebuilds are fast.
COPY go.mod go.sum ./
RUN go mod download

# Copy the rest of the source and build a static binary.
COPY . .
# CGO_ENABLED=0 -> fully static binary (no libc needed at runtime).
# -ldflags "-s -w" -> strip debug info to shrink the binary.
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -o /out/server ./cmd/server

# ---- Stage 2: runtime ----
FROM alpine:3.20

# ca-certificates: needed for outbound TLS (e.g. calling HTTPS APIs).
RUN apk add --no-cache ca-certificates

WORKDIR /app
COPY --from=build /out/server /app/server

EXPOSE 8080
ENTRYPOINT ["/app/server"]
