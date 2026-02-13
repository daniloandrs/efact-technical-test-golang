# eFact Technical Test - Golang

API de gestión de documentos con firma digital usando Go, RabbitMQ y MongoDB.

## 🚀 Inicio Rápido

### Prerequisites
- Docker y Docker Compose
- Go 1.23.2 (opcional, si ejecutas localmente)
- Claves RSA en carpeta `keys/` (public_key.pem y private_key.pem)

### Levantar el Proyecto
```bash
# Configurar variables de entorno
cp .env.example .env  # Crear si no existe

# Iniciar todos los servicios
docker-compose up -d

# o 
docker-compose up -build

# O en desarrollo
docker-compose up
```

Servicios disponibles:
- **MS1 API**: http://localhost:5000
- **RabbitMQ Management**: http://localhost:15672 (guest/guest)
- **MongoDB**: localhost:27017

## 📋 Servicios

### MS1 - API REST (Puerto 5000)
Gestiona documentos fiscales con firma digital.

**Endpoints:**
- `POST /documents` - Crear documento
- `GET /documents` - Listar documentos (limit max 200)
- `GET /documents/{uuid}` - Obtener por UUID
- `PUT /documents/{uuid}` - Actualizar documento
- `DELETE /documents/{uuid}` - Eliminar documento
- `POST /documents/verify` - Verificar firma RSA

**Flujo:** Crear documento → Publica a RabbitMQ → MS2 lo procesa y firma

### MS2 - Procesador de Documentos
Worker que consume documentos desde RabbitMQ, los firma digitalmente con clave privada RSA y actualiza en MongoDB.

**Funciones:**
- Consume eventos de creación
- Genera firma RSA del documento
- Valida y procesa datos
- Actualiza documento en BD

## 🔧 Tecnologías

| Componente | Tech |
|-----------|------|
| Lenguaje | Go 1.23.2 |
| API HTTP | Chi v5 |
| Base de Datos | MongoDB 7 |
| Message Queue | RabbitMQ 3 |
| Criptografía | RSA |
| Decimales | shopspring/decimal |

## 📋 Estructura de Variables de Entorno

```env
PORT=5000
MONGO_URI=mongodb://mongo:27017
MONGO_DB=efact
RABBIT_URL=amqp://guest:guest@rabbitmq:5672/
RABBIT_QUEUE=documents
PUBLIC_KEY_PATH=/keys/public_key.pem
PRIVATE_KEY_PATH=/keys/private_key.pem
```

## 🔐 Configuración de Claves RSA

Generar claves si no existen:
```bash
# Clave privada
openssl genrsa -out keys/private_key.pem 2048

# Clave pública
openssl rsa -in keys/private_key.pem -pubout -out keys/public_key.pem
```

## 📊 Arquitectura

```
Cliente HTTP → MS1 API (valida) → RabbitMQ → MS2 (procesa/firma) → MongoDB
                   ↓
            Verifica firma con RSA
```

## 🐛 Desarrollo Local

Ejecutar MS1:
```bash
cd ms1 && go run cmd/api/main.go
```

Ejecutar MS2:
```bash
cd ms2 && go run cmd/ms2/main.go
```

## 📦 Compilar

```bash
# MS1
cd ms1 && go build -o bin/api cmd/api/main.go

# MS2
cd ms2 && go build -o bin/ms2 cmd/ms2/main.go
```
