# Этап 1. Сборка приложения
FROM golang:1.26-alpine AS builder

WORKDIR /app

# Копируем файлы зависимостей
COPY go.mod go.sum ./
RUN go mod download

# Копируем исходный код
COPY . .

# Собираем исполняемый файл
RUN CGO_ENABLED=0 GOOS=linux go build \
    -trimpath \
    -ldflags="-s -w" \
    -o experiment-comparator ./cmd/server

# Этап 2. Запуск приложения
FROM alpine:3.22

RUN apk add --no-cache ca-certificates

WORKDIR /app

COPY --from=builder /app/experiment-comparator .
COPY --from=builder /app/docs ./docs

EXPOSE 8080

ENV PORT=8080

CMD ["./experiment-comparator"]
