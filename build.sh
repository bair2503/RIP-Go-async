#!/bin/bash
# build.sh

echo "🔨 Сборка Docker образа async-service:v2..."

# Проверяем наличие необходимых файлов
if [ ! -f "main.go" ]; then
    echo "❌ Ошибка: файл main.go не найден!"
    exit 1
fi

# Создаем минимальный go.mod если его нет
if [ ! -f "go.mod" ]; then
    echo "📝 Создание go.mod..."
    cat > go.mod << 'EOF'
module async-calculator-service

go 1.21
EOF
fi

# Создаем go.sum если его нет
if [ ! -f "go.sum" ]; then
    echo "📝 Создание go.sum..."
    touch go.sum
fi

# Создаем простой Dockerfile если его нет
if [ ! -f "Dockerfile" ]; then
    echo "📝 Создание Dockerfile..."
    cat > Dockerfile << 'EOF'
FROM golang:1.21-alpine AS builder
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o async-service main.go

FROM alpine:latest
RUN apk --no-cache add ca-certificates
WORKDIR /root/
COPY --from=builder /app/async-service .
EXPOSE 8082
CMD ["./async-service"]
EOF
fi

# Собираем образ
echo "🏗️  Сборка Docker образа..."
docker build -t async-service:v2 .

# Проверяем успешность сборки
if [ $? -eq 0 ]; then
    echo "✅ Образ успешно собран: async-service:v2"
    echo ""
    echo "Для запуска выполните:"
    echo "  docker run -d -p 8082:8082 --name async-service async-service:v2"
    echo ""
    echo "Или используйте docker-compose:"
    echo "  docker-compose up -d"
else
    echo "❌ Ошибка сборки Docker образа"
    exit 1
fi