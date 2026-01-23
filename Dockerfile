FROM golang:1.25-alpine AS builder

WORKDIR /app

# Установка зависимостей для сборки
RUN apk add --no-cache git

# Копирование go mod файлов
COPY go.mod go.sum ./
RUN go mod download

# Копирование исходного кода
COPY . .

# Сборка приложения
RUN CGO_ENABLED=0 GOOS=linux go build -o chat_api ./cmd/main.go

# Финальный образ
FROM alpine:latest

WORKDIR /app

# Установка необходимых пакетов
RUN apk add --no-cache ca-certificates

# Копирование бинарника
COPY --from=builder /app/chat_api .

# Копирование миграций (должны быть в корне для правильной работы)
COPY migrations ./migrations

EXPOSE 8080

CMD ["./chat_api"]