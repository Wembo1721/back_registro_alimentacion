# Etapa 1: Compilación
FROM golang:1.26-alpine AS builder

WORKDIR /app

# Copiar dependencias
COPY go.mod go.sum ./
RUN go mod download

# Copiar código fuente
COPY . .

# Compilar binario estático sin CGO para máxima ligereza y seguridad
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-w -s" -o backend-app main.go

# Etapa 2: Imagen Final Minimalista
FROM alpine:3.19

RUN apk --no-cache add ca-certificates tzdata
ENV TZ=America/Guayaquil

WORKDIR /root/

# Copiar binario ejecutable desde la etapa anterior
COPY --from=builder /app/backend-app .

EXPOSE 8080

CMD ["./backend-app"]
