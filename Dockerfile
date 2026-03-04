# Etapa de compilación (build)
FROM golang:1.25-alpine AS builder       

WORKDIR /app

# Copiar los archivos de dependencias
COPY go.mod go.sum ./
RUN go mod download

# Copiar todo el código fuente
COPY . ./
# Test
# Compilar el binario
RUN CGO_ENABLED=0 GOOS=linux go build -o app-binary ./cmd/server/

# Etapa final (contenedor mínimo)
FROM alpine:3.19

WORKDIR /app

# Copiar el binario desde la etapa anterior
COPY --from=builder /app/app-binary /app/app-binary

# Exponer el puerto
EXPOSE 8080

# Ejecutar el binario
CMD ["./app-binary"]