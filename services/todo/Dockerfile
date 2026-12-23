# Build context is this folder: docker build -t fde-todo:local services/todo
# The Go version must match the "go" line in go.mod.
FROM golang:1.27.5 AS build
WORKDIR /src
# Download modules first, so that Docker can reuse this step when only code changes.
COPY go.mod go.sum ./
RUN go mod download
COPY . .
# CGO_ENABLED=0 gives one static program, which needs no C libraries to run.
RUN CGO_ENABLED=0 go build -o /todo ./cmd/todo

# nonroot runs the program as user 65532.
FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=build /todo /todo
EXPOSE 8082
ENTRYPOINT ["/todo"]
