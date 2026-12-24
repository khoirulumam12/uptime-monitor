# Stage 1: Build binary Go
FROM golang:alpine AS builder

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o uptime-monitor .

# Stage 2: Runtime image minimal
FROM alpine:latest

# ca-certificates wajib agar request HTTPS & API Telegram tidak error TLS
# tzdata wajib agar zona waktu Asia/Jakarta (WIB) terbaca
RUN apk --no-cache add ca-certificates tzdata

WORKDIR /app

COPY --from=builder /app/uptime-monitor .
COPY --from=builder /app/templates ./templates

ENV TZ=Asia/Jakarta \
    GIN_MODE=release \
    APP_ADDR=:8080

EXPOSE 8080

CMD ["./uptime-monitor"]