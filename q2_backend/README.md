# Banking System API

A simple banking system implemented as a RESTful API with atomic transactions, transaction logging, and comprehensive testing. Built with Go and Gin framework.

## Features

- ✅ **RESTful API** - Clean HTTP endpoints for all operations
- ✅ **Account Management** - Create accounts with name and initial balance
- ✅ **Balance Protection** - Account balance cannot go negative
- ✅ **Deposit/Withdraw** - Add or remove money from accounts
- ✅ **Money Transfer** - Transfer money between accounts
- ✅ **Transaction Logging** - Complete audit trail with timestamps
- ✅ **Atomic Transactions** - All operations are thread-safe and atomic
- ✅ **Comprehensive Testing** - Unit tests and integration tests
- ✅ **Docker Support** - Containerized deployment

## API Endpoints

### Account Management
- `POST /api/v1/accounts` - Create a new account
- `GET /api/v1/accounts` - Get all accounts
- `GET /api/v1/accounts/{id}` - Get account by ID

### Account Operations
- `POST /api/v1/accounts/{id}/deposit` - Deposit money
- `POST /api/v1/accounts/{id}/withdraw` - Withdraw money
- `POST /api/v1/accounts/{id}/transfer` - Transfer money to another account

### Transaction History
- `GET /api/v1/accounts/{id}/transactions` - Get transaction history

### Health Check
- `GET /health` - Health check endpoint

## Quick Start

### Using Docker (Recommended)
```bash
docker-compose up --build
```

### Local Development
```bash
# Install dependencies
go mod tidy

# Run the server
go run ./cmd/server

# Generate mocks
make generate-mocks

# Run tests
make test
```

## API Usage Examples

### Create Account
```bash
curl -X POST http://localhost:8080/api/v1/accounts \
  -H "Content-Type: application/json" \
  -d '{"name": "John Doe", "balance": 1000.0}'
```

### Deposit Money
```bash
curl -X POST http://localhost:8080/api/v1/accounts/ACC000001/deposit \
  -H "Content-Type: application/json" \
  -d '{"amount": 500.0}'
```

### Transfer Money
```bash
curl -X POST http://localhost:8080/api/v1/accounts/ACC000001/transfer \
  -H "Content-Type: application/json" \
  -d '{"to_id": "ACC000002", "amount": 100.0}'
```

## Testing

### Unit Tests
```bash
go test -v ./internal/services
```

### Integration Tests
```bash
go test -v ./internal/handlers
```

### All Tests with Coverage
```bash
go test -v -cover ./...
```

## Architecture

### Core Components
- **BankingService**: Main business logic with thread-safe operations
- **Account**: Represents a bank account with ID, name, and balance
- **Transaction**: Logs all account activities with timestamps
- **API Handlers**: RESTful endpoints using Gin framework

### Thread Safety
- All operations are protected by `sync.RWMutex`
- Atomic transactions ensure data consistency
- Concurrent operations are safely handled

### In-Memory Storage
- Data is stored in memory (no persistence)
- Perfect for testing and development
- Can be easily extended to use databases

## Docker Commands

### Build and Run
```bash
# Build the image
docker build -t banking-api .

# Run the container
docker run -p 8080:8080 banking-api

# Or use docker-compose
docker-compose up --build
```

## Production Considerations

For production deployment, consider:
- Database persistence (PostgreSQL, MySQL)
- Authentication and authorization
- Rate limiting
- Logging and monitoring
- SSL/TLS encryption
- Load balancing

## License

This project is for educational purposes.