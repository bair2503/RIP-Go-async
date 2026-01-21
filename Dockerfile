FROM golang:1.21-alpine AS builder

WORKDIR /app

# Создаем go.mod если его нет
RUN echo 'module async-calculator-service' > go.mod && \
    echo 'go 1.21' >> go.mod

# Копируем код
COPY main.go .

# Компилируем
RUN CGO_ENABLED=0 GOOS=linux go build -o async-service main.go

FROM alpine:latest
RUN apk --no-cache add ca-certificates
WORKDIR /root/
COPY --from=builder /app/async-service .
EXPOSE 8082
CMD ["./async-service"]
