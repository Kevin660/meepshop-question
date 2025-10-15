# Simple Banking System

A simple banking system with Go backend and Vue.js frontend.

## Project Structure

```
├── q2_backend/          # Go backend service
│   ├── cmd/server/     # Main application entry
│   ├── internal/       # Internal packages
│   │   ├── handlers/   # HTTP handlers
│   │   ├── services/   # Business logic
│   │   ├── models/     # Data models
│   │   └── middleware/ # Middleware
│   ├── pkg/           # Public packages
│   └── Dockerfile     # Backend Docker config
├── q2_frontend/        # Vue.js frontend
│   ├── index.html     # Main page
│   ├── app.js         # Vue.js application
│   ├── nginx.conf     # Nginx configuration
│   └── Dockerfile     # Frontend Docker config
└── docker-compose.yml # Docker Compose configuration
```

## Features

### Backend (Go)
- RESTful API design
- Account management (create, query, delete)
- Banking operations (deposit, withdraw, transfer)
- Transaction history
- Health check endpoint
- Complete unit tests and integration tests

### Frontend (Vue.js)
- Responsive design (Bootstrap 5)
- Account list display
- Banking operation interface
- Transaction history view
- Real-time notification system

## Quick Start

### Using Docker (Recommended)

1. **Start all services**:
   ```bash
   docker-compose up --build
   ```

2. **Access the application**:
   - Frontend: http://localhost
   - Backend API: http://localhost:8080
   - Health check: http://localhost:8080/health

3. **Stop services**:
   ```bash
   docker-compose down
   ```

### Manual Setup

#### Backend
```bash
cd q2_backend
go run cmd/server/main.go
```

#### Frontend
```bash
cd q2_frontend
python3 -m http.server 8000
```

## API Documentation

### Account Management
- `POST /api/v1/accounts` - Create account
- `GET /api/v1/accounts` - Get all accounts
- `GET /api/v1/accounts/{id}` - Get specific account

### Banking Operations
- `POST /api/v1/accounts/{id}/deposit` - Deposit money
- `POST /api/v1/accounts/{id}/withdraw` - Withdraw money
- `POST /api/v1/accounts/{id}/transfer` - Transfer money

### Transaction History
- `GET /api/v1/accounts/{id}/transactions` - Get transaction history

### Health Check
- `GET /health` - Service health status

## Development

### Run Tests
```bash
cd q2_backend
go test ./...
```

### Code Coverage
```bash
cd q2_backend
go test -cover ./...
```

## Technology Stack

### Backend
- **Language**: Go 1.23
- **Framework**: Gin
- **Testing**: Testify + Uber-go/mock
- **Container**: Docker

### Frontend
- **Framework**: Vue.js 3
- **Styling**: Bootstrap 5
- **HTTP Client**: Fetch API
- **Container**: Nginx

## Deployment

### Docker Compose
```bash
# Production environment
docker-compose -f docker-compose.yml up -d

# View logs
docker-compose logs -f

# Stop services
docker-compose down
```

### Environment Variables
- `GIN_MODE`: Gin runtime mode (debug/release)
- `PORT`: Service port (default 8080)

## Troubleshooting

### Common Issues

1. **Port conflicts**:
   - Ensure ports 80 and 8080 are not occupied
   - Modify port mapping in `docker-compose.yml`

2. **Services won't start**:
   - Check if Docker is running
   - View container logs: `docker-compose logs`

3. **Frontend can't connect to backend**:
   - Ensure backend health check passes
   - Check Nginx proxy configuration

### Debug Commands
```bash
# Check container status
docker-compose ps

# View specific service logs
docker-compose logs backend
docker-compose logs frontend

# Enter container for debugging
docker-compose exec backend sh
docker-compose exec frontend sh
```