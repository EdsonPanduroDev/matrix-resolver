# Matrix Processing API

Sistema de procesamiento de matrices compuesto por dos APIs independientes y una aplicación frontend. Permite registrar usuarios, autenticarse, procesar matrices mediante factorización QR y obtener estadísticas de los resultados.

## Arquitectura

El proyecto está compuesto por los siguientes servicios:

| Servicio | Tecnología | Responsabilidad |
|---|---|---|
| Frontend | React + TypeScript + Vite | Interfaz de usuario y visualización de resultados |
| Go API | Go + Fiber | Validación, rotación de matrices, factorización QR y orquestación |
| Node API | Node.js + Express + TypeScript | Cálculo de estadísticas de matrices |
| Base de datos | PostgreSQL | Persistencia de usuarios, refresh tokens e historial |
| Infraestructura | Docker + Docker Compose + Nginx | Contenedorización, ejecución y proxy inverso |

### Flujo de procesamiento

1. El usuario inicia sesión desde el frontend.
2. El frontend envía una matriz a la API Go.
3. Go valida la matriz y realiza su rotación de 90 grados en sentido horario.
4. Go calcula la factorización QR.
5. Go envía las matrices Q y R a la API Node.js.
6. Node.js calcula las estadísticas de ambas matrices.
7. Go consolida los resultados y responde al frontend.
8. El frontend presenta las matrices y sus estadísticas.

## Tecnologías utilizadas

- Go
- Fiber
- Gonum
- Node.js
- Express
- TypeScript
- React
- Vite
- PostgreSQL
- Docker
- Docker Compose
- Nginx

## Estructura del proyecto

```text
technical-challenge/
├── go-api/
│   ├── config/
│   ├── handlers/
│   ├── middleware/
│   ├── models/
│   ├── repositories/
│   ├── services/
│   └── main.go
│
├── node-api/
│   └── src/
│       ├── controllers/
│       ├── services/
│       ├── routes/
│       └── index.ts
│
├── frontend/
│   ├── src/
│   ├── Dockerfile
│   ├── nginx.conf
│   └── package.json
│
├── database/
│   └── migrations/
│
├── docker-compose.yml
└── README.md
```

## Requisitos previos

- Docker
- Docker Compose

Para ejecutar los servicios individualmente también se necesitan Go, Node.js y PostgreSQL.

## Configuración

Crear un archivo `.env` en la raíz del proyecto tomando como referencia `.env.example`.

Variables necesarias:

```env
NODE_API_URL=http://node-api:3001

POSTGRES_DB=matrix_db
POSTGRES_USER=matrix_user
POSTGRES_PASSWORD=change_me
POSTGRES_PORT=5432

JWT_SECRET=change_me
NODE_SERVICE_TOKEN=change_me

CORS_ALLOWED_ORIGINS=http://localhost:5173,http://localhost:8080
```

Los valores anteriores son ejemplos. No utilizar credenciales de ejemplo en producción.

## Ejecución con Docker

Desde la raíz del proyecto:

```bash
docker compose up --build -d
```

Comprobar el estado de los servicios:

```bash
docker compose ps
```

Consultar los logs:

```bash
docker compose logs -f
```

Para detener los servicios:

```bash
docker compose down
```

La aplicación frontend estará disponible en:

http://localhost:8080

## Endpoints principales

### Autenticación — Go API

| Método | Endpoint | Descripción |
|---|---|---|
| POST | `/auth/register` | Registrar un usuario |
| POST | `/auth/login` | Iniciar sesión |
| POST | `/auth/refresh` | Renovar tokens |
| POST | `/auth/logout` | Revocar refresh token |

### Procesamiento — Go API

| Método | Endpoint | Descripción |
|---|---|---|
| POST | `/process-matrix` | Procesar una matriz y obtener los resultados |

El endpoint de procesamiento requiere autenticación mediante JWT.

## Funcionalidades

- Registro e inicio de sesión.
- Autenticación mediante JWT.
- Renovación y revocación de refresh tokens.
- Validación de matrices.
- Rotación de matrices 90 grados en sentido horario.
- Factorización QR.
- Comunicación entre servicios mediante HTTP.
- Cálculo de estadísticas de las matrices Q y R.
- Visualización de matrices y estadísticas.
- Persistencia de datos en PostgreSQL.

## Pruebas

Para ejecutar las pruebas de Node.js:

```bash
cd node-api
npm install
npm test
```

Las pruebas de Go pueden ejecutarse con:

```bash
cd go-api
go test ./...
```
