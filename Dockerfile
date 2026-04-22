# Etapa de compilación (build)
FROM golang:1.25-alpine AS builder        

WORKDIR /app

# Aprovechar el caché de capas para las dependencias
COPY go.mod go.sum ./
RUN go mod download

# Copiar código y compilar
COPY . ./
RUN CGO_ENABLED=0 GOOS=linux go build -o app-binary ./cmd/server/

# Etapa final (contenedor mínimo)
FROM alpine:3.19

WORKDIR /app

# --- PASO CLAVE: Instalar tzdata para manejar zonas horarias ---
RUN apk add --no-cache tzdata

# Configurar la zona horaria por defecto a Perú
ENV TZ=America/Lima

# Copiar el binario desde la etapa anterior
COPY --from=builder /app/app-binary /app/app-binary

# Exponer el puerto
EXPOSE 8080

# Ejecutar el binario
CMD ["./app-binary"]