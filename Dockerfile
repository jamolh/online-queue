# Build stage
FROM golang:1.21-alpine AS builder

# Установка необходимых пакетов
RUN apk add --no-cache git make

# Рабочая директория
WORKDIR /app

# Копирование go.mod и go.sum
COPY go.mod go.sum ./

# Загрузка зависимостей
RUN go mod download

# Копирование исходного кода
COPY . .

# Сборка приложения
RUN CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o queue-service ./cmd/queue-service

# Runtime stage
FROM alpine:latest

# Установка ca-certificates для HTTPS
RUN apk --no-cache add ca-certificates tzdata

# Создание непривилегированного пользователя
RUN addgroup -g 1000 appuser && \
    adduser -D -u 1000 -G appuser appuser

WORKDIR /home/appuser

# Копирование бинарника из builder
COPY --from=builder /app/queue-service .
COPY --from=builder /app/configs ./configs

# Права на выполнение
RUN chown -R appuser:appuser /home/appuser

# Переключение на непривилегированного пользователя
USER appuser

# Порт приложения (если будет добавлен HTTP сервер)
EXPOSE 8080

# Запуск приложения
CMD ["./queue-service"]

