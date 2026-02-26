FROM golang:1.22-alpine AS builder
WORKDIR /app
COPY . .
RUN go mod download || true
RUN go build ./cmd/api ./cmd/ingest ./cmd/runtime || true

FROM golang:1.22-alpine
WORKDIR /app
COPY --from=builder /app /app
CMD ["go", "version"]
