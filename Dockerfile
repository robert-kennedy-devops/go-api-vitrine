# --- build stage ---
FROM golang:1.21-alpine AS builder

WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o /api ./cmd/api

# --- runtime stage ---
FROM alpine:3.19

RUN addgroup -S app && adduser -S app -G app
USER app

COPY --from=builder /api /api

EXPOSE 8080
ENTRYPOINT ["/api"]
