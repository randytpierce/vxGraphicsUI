# Start from the official Golang image for building
FROM golang:1.25.1 AS builder

WORKDIR /app

# Copy go mod and sum files, then fetch dependencies
COPY go.mod go.sum ./
RUN go mod download

# Copy the rest of the source code
COPY . .

# Build the Go app
RUN CGO_ENABLED=0 go build -installsuffix 'static' -o gslgoviewer

# Switch to a minimal image for running
FROM gcr.io/distroless/static-debian12

WORKDIR /app

# Switch Gin to production mode
ENV GIN_MODE=release

# Copy the built binary and static/templates
COPY --from=builder /app/gslgoviewer .
COPY --from=builder /app/templates ./templates
COPY --from=builder /app/static ./static

# Expose the port (default 8080)
EXPOSE 8080

USER nonroot:nonroot

ENTRYPOINT [ "/app/gslgoviewer" ]

