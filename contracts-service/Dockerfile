FROM golang:1.25-alpine AS builder

WORKDIR /app

# go.sum в репозитории нет, поэтому go mod tidy сам скачает зависимости
# и создаст go.sum во время сборки
COPY go.mod ./
COPY . .
RUN go mod tidy

RUN CGO_ENABLED=0 GOOS=linux go build -o contracts-service .

# ── Runtime stage ─────────────────────────────────────────────────────────────
FROM alpine:latest

RUN apk --no-cache add ca-certificates tzdata

WORKDIR /app
COPY --from=builder /app/contracts-service .

EXPOSE 8001

CMD ["./contracts-service"]
