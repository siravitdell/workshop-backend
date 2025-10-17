# KBTG Backend API

[![Go Version](https://img.shields.io/badge/Go-1.21+-blue.svg)](https://golang.org)
[![Fiber Version](https://img.shields.io/badge/Fiber-v2.52.9-green.svg)](https://github.com/gofiber/fiber)
[![License](https://img.shields.io/badge/license-MIT-blue.svg)](LICENSE)

A modern, scalable REST API backend built with Go and Fiber framework, implementing Clean Architecture principles for user management and point transfer systems.

## 📋 Table of Contents

- [Features](#features)
- [Architecture](#architecture)
- [Prerequisites](#prerequisites)
- [Installation](#installation)
- [Configuration](#configuration)
- [API Documentation](#api-documentation)
- [Development](#development)
- [Testing](#testing)
- [Deployment](#deployment)
- [Contributing](#contributing)
- [License](#license)

## ✨ Features

- **User Management**: Complete CRUD operations for user entities
- **Point Transfer System**: Secure point transfer between users with transaction logging
- **Clean Architecture**: Well-structured codebase following Clean Architecture principles
- **Database Integration**: SQLite with GORM ORM for data persistence
- **API Documentation**: OpenAPI 3.1.0 specification with comprehensive examples
- **Audit Trail**: Complete transaction history with point ledger tracking
- **Error Handling**: Comprehensive error handling with proper HTTP status codes
- **Validation**: Input validation for all API endpoints

## 🏗️ Architecture

This project follows Clean Architecture principles with clear separation of concerns:

```
├── domain/           # Business entities and core logic
│   └── entity/       # Domain entities (User, Transfer, PointLedger)
├── application/      # Application business rules
│   └── service/      # Business logic and use cases
├── infrastructure/   # External concerns (database, external APIs)
│   ├── database/     # Database configuration
│   └── repository/   # Data access layer
├── interfaces/       # Interface adapters
│   ├── handler/      # HTTP handlers
│   └── router/       # Route definitions
└── docs/            # Documentation
```

### Layer Dependencies
- **Domain**: No dependencies (core business logic)
- **Application**: Depends only on Domain
- **Infrastructure**: Implements Domain interfaces
- **Interfaces**: Depends on Application and Domain

## 🔧 Prerequisites

- **Go**: Version 1.21 or higher
- **SQLite**: For local development
- **Git**: For version control

## 🚀 Installation

### 1. Clone the repository
```bash
git clone <repository-url>
cd backend
```

### 2. Install dependencies
```bash
go mod tidy
```

### 3. Initialize database
```bash
# Database will be automatically created on first run
go run server.go
```

### 4. Verify installation
```bash
curl http://localhost:3000/users
```

## ⚙️ Configuration

### Environment Variables

| Variable | Description | Default | Required |
|----------|-------------|---------|----------|
| `PORT` | Server port | `3000` | No |
| `DB_PATH` | SQLite database path | `users.db` | No |
| `LOG_LEVEL` | Logging level | `info` | No |

### Database Configuration

The application uses SQLite for local development. The database file will be created automatically in the project root.

## 📚 API Documentation

### Base URL
```
http://localhost:3000
```

### Endpoints Overview

| Method | Endpoint | Description |
|--------|----------|-------------|
| GET | `/users` | Get all users |
| GET | `/users/:id` | Get user by ID |
| POST | `/users` | Create new user |
| PUT | `/users/:id` | Update user |
| DELETE | `/users/:id` | Delete user |
| POST | `/transfers` | Create point transfer |
| GET | `/transfers` | Get all transfers |
| GET | `/transfers/:id` | Get transfer by ID |

### User Management

#### Create User
```bash
curl -X POST http://localhost:3000/users \
  -H "Content-Type: application/json" \
  -d '{
    "name": "John Doe",
    "email": "john@example.com",
    "membership": "GOLD"
  }'
```

#### Get All Users
```bash
curl http://localhost:3000/users
```

### Point Transfer System

#### Create Transfer
```bash
curl -X POST http://localhost:3000/transfers \
  -H "Content-Type: application/json" \
  -d '{
    "fromUserId": 1,
    "toUserId": 2,
    "amount": 100
  }'
```

### Complete API Specification

For detailed API documentation with schemas and examples, see [`result.yaml`](result.yaml) - our OpenAPI 3.1.0 specification.

## 🛠️ Development

### Project Structure
```
backend/
├── server.go                 # Application entry point
├── go.mod                   # Go module definition
├── go.sum                   # Go module checksums
├── result.yaml              # OpenAPI specification
├── database.md              # Database documentation
├── domain/
│   └── entity/
│       ├── user.go          # User entity and interfaces
│       └── transfer.go      # Transfer and PointLedger entities
├── application/
│   └── service/
│       ├── user_service.go      # User business logic
│       └── transfer_service.go  # Transfer business logic
├── infrastructure/
│   ├── database/
│   │   └── database.go      # Database configuration
│   └── repository/
│       ├── user_repository.go      # User data access
│       └── transfer_repository.go  # Transfer data access
└── interfaces/
    ├── handler/
    │   ├── user_handler.go      # User HTTP handlers
    │   └── transfer_handler.go  # Transfer HTTP handlers
    └── router/
        └── router.go        # Route definitions
```

### Development Workflow

1. **Start the server**:
   ```bash
   go run server.go
   ```

2. **Make changes**: Edit code following Clean Architecture principles

3. **Test endpoints**: Use curl or your preferred HTTP client

4. **Check database**: SQLite browser or command line tools

### Code Style Guidelines

- Follow standard Go conventions (`go fmt`, `go vet`)
- Use meaningful variable and function names
- Add comprehensive comments for public APIs
- Implement proper error handling
- Write unit tests for business logic
- Use dependency injection for better testability

## 🧪 Testing

### Run Tests
```bash
# Run all tests
go test ./...

# Run tests with coverage
go test -cover ./...

# Run tests with verbose output
go test -v ./...
```

### Test Structure
- Unit tests for services and repositories
- Integration tests for handlers
- Database tests with test fixtures

## 🚀 Deployment

### Docker Deployment
```bash
# Build Docker image
docker build -t kbtg-backend .

# Run container
docker run -p 3000:3000 kbtg-backend
```

### Production Considerations
- Use PostgreSQL or MySQL for production
- Implement proper logging and monitoring
- Add rate limiting and security headers
- Configure HTTPS and SSL certificates
- Set up proper backup strategies

## 🤝 Contributing

### Development Guidelines

1. **Branch Naming**: Use descriptive branch names
   - `feature/user-authentication`
   - `bugfix/transfer-validation`
   - `docs/api-documentation`

2. **Commit Messages**: Follow conventional commits
   ```
   feat: add user authentication endpoint
   fix: resolve transfer amount validation
   docs: update API documentation
   refactor: improve error handling
   ```

3. **Code Review**: All changes require review
   - Ensure code follows Go best practices
   - Verify tests pass and coverage is maintained
   - Check API documentation is updated

4. **Pull Request Process**:
   - Create feature branch from `main`
   - Make your changes with tests
   - Update documentation if needed
   - Submit pull request with clear description

### Code Quality Standards

- **Test Coverage**: Maintain >80% test coverage
- **Documentation**: All public APIs must be documented
- **Performance**: Consider performance implications
- **Security**: Follow security best practices
- **Error Handling**: Implement comprehensive error handling

## 📄 License

This project is licensed under the MIT License - see the [LICENSE](LICENSE) file for details.

## 📞 Support

For questions, issues, or contributions:

- **Email**: [team@kbtg.tech](mailto:team@kbtg.tech)
- **Issues**: Create an issue in this repository
- **Documentation**: Check the `docs/` directory for additional guides

## 🏢 About KBTG

KBTG (Kasikorn Business-Technology Group) is a leading financial technology company driving digital transformation in Southeast Asia. This project represents our commitment to modern software architecture and development practices.

**Address**: KBTG Building, 46/6 Popular Rd, Ban Mai, Pak Kret District, Nonthaburi 11120

---

Made with ❤️ by KBTG Engineering Team