# Multi-stage build для минимального размера образа
FROM golang:1.21-alpine AS builder

# Установка необходимых пакетов для сборки
RUN apk add --no-cache git ca-certificates tzdata

# Рабочая директория
WORKDIR /build

# Копируем go.mod и go.sum для кеширования зависимостей
COPY go.mod go.sum ./
RUN go mod download

# Копируем исходный код
COPY . .

# Сборка бинарника с оптимизацией
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build \
    -ldflags="-w -s" \
    -o gmaps2waze \
    ./cmd/gmaps2waze

# Финальный образ на основе scratch (минимальный размер)
FROM alpine:latest

# Метаданные образа
LABEL org.opencontainers.image.source="https://github.com/v9lijj/gmaps2waze"
LABEL org.opencontainers.image.description="Telegram bot for converting Google Maps links to Waze"
LABEL org.opencontainers.image.licenses="MIT"

# Установка CA сертификатов для HTTPS
RUN apk --no-cache add ca-certificates tzdata

# Создание непривилегированного пользователя
RUN addgroup -g 1000 appuser && \
    adduser -D -u 1000 -G appuser appuser

# Рабочая директория
WORKDIR /app

# Копируем бинарник из builder
COPY --from=builder /build/gmaps2waze .

# Права на выполнение
RUN chmod +x gmaps2waze

# Переключаемся на непривилегированного пользователя
USER appuser

# Healthcheck (опционально, если добавите эндпоинт)
# HEALTHCHECK --interval=30s --timeout=3s --start-period=5s --retries=3 \
#   CMD ["/app/gmaps2waze", "healthcheck"]

# Запуск приложения
ENTRYPOINT ["/app/gmaps2waze"]
