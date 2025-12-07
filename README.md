# BiTaksi - Taxi Driver Management System

## Features

- **Driver Management**: Create, update, and list taxi drivers
- **Location-based Services**: Find nearby taxis using Haversine distance calculation
- **Microservices Architecture**: Independent Driver Service and API Gateway
- **Clean Architecture**: Domain-Driven Design with layered architecture
- **Docker Support**: Full Docker and Docker Compose setup
- **OpenAPI Documentation**: Complete Swagger API documentation

## Project Structure

```
BiTaksi/
├── driver-service/          # Driver microservice
│   ├── cmd/
│   │   └── app/
│   │       └── main.go
│   ├── internal/
│   │   ├── domain/          # Domain layer (entities, interfaces)
│   │   ├── application/     # Application layer (use cases, DTOs)
│   │   ├── infrastructure/  # Infrastructure layer (MongoDB, config)
│   │   └── interfaces/      # Interfaces layer (HTTP handlers)
│   └── go.mod
│
├── api-gateway/             # API Gateway
│   ├── cmd/
│   │   └── gateway/
│   │       └── main.go
│   ├── internal/
│   │   ├── config/
│   │   ├── infrastructure/  # HTTP client, middleware, logger
│   │   └── interfaces/      # Proxy handlers
│   └── go.mod
│
├── docs/
│   └── swagger.yaml         # OpenAPI documentation
│
├── docker-compose.yml       # Docker Compose configuration
├── driver-service.Dockerfile
├── api-gateway.Dockerfile
└── .env.example
```

## Prerequisites

- Go 1.21+
- Docker & Docker Compose
- MongoDB 5.0+ (or use Docker)

## Quick Start with Docker

1. **Clone the repository**

```bash
git clone <repo-url>
cd BiTaksi
```

2. **Start all services**

```bash
docker-compose up --build
```

3. **Services will be available at**:
   - API Gateway: `http://localhost:3000`
   - Driver Service: `http://localhost:3001`
   - MongoDB: `mongodb://localhost:27017`

## Local Development


## API Endpoints


### Driver Management

- `POST /drivers` - Create a new driver
- `GET /drivers` - List all drivers (with pagination)
- `PUT /drivers/{id}` - Update driver information
- `GET /drivers/nearby` - Find nearby drivers by location

### Example Requests

**Create Driver**

```bash
curl -X POST http://localhost:3000/drivers \
  -H "Content-Type: application/json" \
  -d '{
    "firstName": "Ahmet",
    "lastName": "Demir",
    "plate": "34ABC123",
    "taxiType": "sari",
    "carBrand": "Toyota",
    "carModel": "Corolla",
    "lat": 41.0431,
    "lon": 29.0099
  }'
```

**List Drivers**

```bash
curl "http://localhost:3000/drivers?page=1&pageSize=20"
```

**Find Nearby Drivers**

```bash
curl "http://localhost:3000/drivers/nearby?lat=41.0431&lon=29.0099&taxiType=sari&radius=6"
```

**Update Driver**

```bash
curl -X PUT http://localhost:3000/drivers/507f1f77bcf86cd799439011 \
  -H "Content-Type: application/json" \
  -d '{
    "firstName": "Mehmet"
  }'
```

## Environment Variables

### Driver Service (`.env` or environment)

```
MONGO_URI=mongodb://localhost:27017
PORT=3001
APP_ENV=development
```

### API Gateway (`.env` or environment)

```
PORT=3000
DRIVER_SERVICE_URL=http://localhost:3001
APP_ENV=development
```
