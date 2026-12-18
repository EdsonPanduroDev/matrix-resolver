# Matrix Resolver API

Sistema de procesamiento de matrices compuesto por dos APIs independientes y una aplicación frontend. Permite registrar usuarios, autenticarse, procesar matrices mediante factorización QR y obtener estadísticas de los resultados.

## Demo

- **Aplicación web:** http://3.142.53.123
- **Go API:** http://3.142.53.123:3000
- **Node API:** http://3.142.53.123:3001 (acceso restringido por IP en las APIs)

> Desplegado en AWS EC2 mediante Docker Compose. La dirección IP puede cambiar y lo actualizaré cuando se dé el caso.

## Arquitectura

| Servicio | Tecnología | Responsabilidad |
|---|---|---|
| Frontend | React + TypeScript + Vite | Interfaz de usuario y visualización |
| Go API | Go + Fiber | Validación, rotación, factorización QR y orquestación |
| Node API | Node.js + Express + TypeScript | Cálculo de estadísticas |
| Base de datos | PostgreSQL 17 | Usuarios, refresh tokens e historial |
| Infraestructura | Docker + Docker Compose + Nginx | Contenedorización y proxy inverso |

### Flujo de procesamiento

1. El usuario inicia sesión desde el frontend.
2. El frontend envía una matriz a la API Go.
3. Go valida la matriz y realiza su rotación de 90° en sentido horario.
4. Go calcula la factorización QR.
5. Go envía las matrices Q y R a Node.js.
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
- AWS EC2

## Estructura del proyecto

```text
matrix-resolver/
├── go-api/
│   ├── config/
│   ├── handlers/
│   ├── middleware/
│   ├── models/
│   ├── repositories/
│   ├── services/
│   └── main.go
├── node-api/
│   └── src/
│       ├── controllers/
│       ├── services/
│       ├── routes/
│       └── index.ts
├── frontend/
│   ├── src/
│   ├── Dockerfile
│   ├── nginx.conf
│   └── package.json
├── database/
│   └── migrations/
├── docker-compose.yml
├── .env.example
└── README.md
```

## Requisitos previos

- Docker
- Docker Compose
- Git

Para ejecutar los servicios individualmente, en local, también se necesitan Go, Node.js y PostgreSQL.

## Configuración

Clonar el repositorio:

```bash
git clone https://github.com/EdsonPanduroDev/matrix-resolver.git
cd matrix-resolver
```

Crear el archivo `.env` tomando como referencia `.env.example`:

```bash
cp .env.example .env
```

Configurar las variables de entorno:

```env
NODE_API_URL=http://node-api:3001

POSTGRES_DB=matrix_db
POSTGRES_USER=matrix_user
POSTGRES_PASSWORD=change_me
POSTGRES_PORT=5432

JWT_SECRET=change_me
NODE_SERVICE_TOKEN=change_me

CORS_ALLOWED_ORIGINS=http://localhost:5173
```

Los valores anteriores son ejemplos. Generar credenciales seguras, el `.env` no se subirá igualmente.

## Ejecución con Docker

Construir e iniciar los servicios:

```bash
docker compose up -d --build
```

Comprobar el estado:

```bash
docker compose ps
```

Consultar logs:

```bash
docker compose logs -f
```

Detener los servicios:

```bash
docker compose down
```

## Despliegue en AWS EC2

La aplicación está desplegada en una instancia EC2 con Amazon Linux 2023.

Servicios publicados:

| Servicio | Puerto | Acceso |
|---|---:|---|
| Frontend / Nginx | 80 | Público |
| Go API | 3000 | Restringido por IP |
| Node API | 3001 | Restringido por IP |
| PostgreSQL | 5432 | Red interna Docker |

El frontend utiliza Nginx como proxy inverso para comunicarse con Go. Las APIs Go y Node se comunican mediante la red interna de Docker.

PostgreSQL no está expuesto públicamente.

### Acceso a la aplicación

- Frontend: `http://3.142.53.123`
- Go API: `http://3.142.53.123:3000`
- Node API: `http://3.142.53.123:3001`

Los puertos 3000 y 3001 están restringidos a la IP autorizada en el Security Group de AWS.

## Endpoints principales

### Autenticación — Go API

| Método | Endpoint | Descripción |
|---|---|---|
| POST | `/auth/register` | Registrar usuario |
| POST | `/auth/login` | Iniciar sesión |
| POST | `/auth/refresh` | Renovar tokens |
| POST | `/auth/logout` | Revocar refresh token |

### Procesamiento — Go API

| Método | Endpoint | Descripción |
|---|---|---|
| POST | `/process-matrix` | Procesar matriz y obtener resultados |

El endpoint de procesamiento requiere autenticación mediante JWT.

### Ejemplo de acceso desde Postman

```http
POST http://3.142.53.123:3000/auth/login
Content-Type: application/json
```

Para ejecutar las solicitudes se deben utilizar los cuerpos JSON definidos por cada endpoint.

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
- Historial de operaciones.

## Pruebas

Pruebas de Node.js:

```bash
cd node-api
npm install
npm test
```

Pruebas de Go:

```bash
cd go-api
go test ./...
```

---

**Desarrollado con Go, Node.js, React y PostgreSQL.**
