# Build stage. The Go version matches the "go" line in go.mod.
FROM golang:1.27.5 AS build
WORKDIR /src

# Download the modules first, so Docker can reuse them when only code changes.
COPY go.mod go.sum ./
RUN go mod download

COPY . .
# CGO_ENABLED=0 builds a program that needs no C libraries.
RUN CGO_ENABLED=0 go build -o /out/auth ./cmd/auth

# Run stage. The "nonroot" image runs as user 65532.
FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=build /out/auth /auth
ENTRYPOINT ["/auth"]
