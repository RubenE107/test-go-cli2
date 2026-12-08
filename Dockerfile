# Etapa 1: Compilación
FROM golang:1.22-alpine AS builder
WORKDIR /app

# Copiamos todo el código fuente
COPY . .

# go mod tidy descarga las dependencias y genera el go.sum automáticamente
RUN go mod tidy

# Compilamos el binario estático
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -o /main .

# Etapa 2: Imagen final
FROM alpine:latest
RUN apk --no-cache add ca-certificates tzdata
WORKDIR /root/
COPY --from=builder /main .
EXPOSE 8080
CMD ["./main"]
