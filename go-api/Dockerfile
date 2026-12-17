
# Etapa de compilación
FROM golang:alpine AS builder

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o go-api .

# Etapa de ejecución
FROM alpine:latest

WORKDIR /app

COPY --from=builder /app/go-api .

EXPOSE 3000

CMD ["./go-api"]
