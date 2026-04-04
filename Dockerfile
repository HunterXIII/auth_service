# --- ЭТАП 1: Сборка ---
    FROM golang:1.25-alpine AS builder

    # Устанавливаем рабочую директорию внутри контейнера
    WORKDIR /app
    
    # Копируем файлы зависимостей и скачиваем их
    # Это делается отдельным шагом для кэширования слоев Docker
    COPY go.mod go.sum ./
    RUN go mod download
    
    # Копируем весь исходный код проекта
    COPY . .
    
    # Собираем статически скомпилированный бинарный файл
    # CGO_ENABLED=0 нужен для работы в облегченных образах типа alpine
    RUN CGO_ENABLED=0 GOOS=linux go build -o /auth_service ./cmd/auth_service/main.go
    
    # --- ЭТАП 2: Финальный образ ---
    FROM alpine:latest
    
    # Устанавливаем сертификаты (нужны для защищенных соединений, например, с БД в облаке)
    RUN apk --no-cache add ca-certificates
    
    WORKDIR /root/
    
    # Копируем только исполняемый файл из этапа сборки
    COPY --from=builder /auth_service .
    
    # Если тебе нужны конфигурационные файлы или контракты API внутри контейнера:
    COPY --from=builder /app/api ./api
    COPY --from=builder /app/.env .
    
    # Открываем порты: 50051 для gRPC и 8080 для HTTP (Swagger)
    EXPOSE 50051 8080
    
    # Команда для запуска приложения
    CMD ["./auth_service"]