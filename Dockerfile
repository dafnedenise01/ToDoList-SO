# ============================
# STAGE 1: Builder
# ============================
FROM golang:1.25-alpine AS builder

WORKDIR /app

RUN apk add --no-cache git

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN go build -o todo-api main.go

# ============================
# STAGE 2: Runner
# ============================
FROM alpine:latest

WORKDIR /app

COPY --from=builder /app/todo-api /app/todo-api

EXPOSE 8080

# Esta env será pisada por docker-compose
ENV DB_URL="postgres://postgres:postgres@db:5432/postgres?sslmode=disable"

CMD ["/app/todo-api"]
