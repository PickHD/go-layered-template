# Go Layered Template

A production-ready Golang boilerplate for building RESTful APIs using a clean layered architecture pattern.

## Overview

This template provides a solid foundation for building scalable, maintainable Go applications with clear separation of concerns. It implements a layered architecture following Clean Architecture principles with proper dependency injection, making it easy to quickly develop new APIs while maintaining code quality.

## Tech Stack

| Component         | Technology                            |
| ----------------- | ------------------------------------- |
| **Go Version**    | 1.25+                                 |
| **Web Framework** | [Echo](https://echo.labstack.com/) v4 |
| **ORM**           | [GORM](https://gorm.io/)              |
| **Database**      | PostgreSQL                            |
| **Logging**       | [Zap](https://github.com/uber-go/zap) |
| **Config**        | godotenv                              |

## Project Structure

```
go-layered-template/
├── cmd/
│   └── main.go                    # Application entry point
├── internal/                      # Private application code
│   ├── bootstrap/
│   │   └── container.go          # Dependency injection container
│   ├── dto/
│   │   └── *.go                  # Data to Object
│   ├── config/
│   │   └── config.go             # Configuration management
│   ├── controller/
│   │   └── health.go             # HTTP controllers/handlers
│   ├── infrastructure/
│   │   └── postgres.go           # Database connection setup
│   ├── repository/
│   │   └── health.go             # Data access layer
│   ├── route/
│   │   └── api.go                # HTTP routing and middleware
│   └── service/
│       └── health.go             # Business logic layer
├── pkg/                          # Public reusable packages
│   ├── logger/
│   │   └── logger.go             # Logging utilities
│   └── response/
│       └── http.go               # HTTP response utilities
├── .env.example                  # Environment variables template
├── .gitignore
├── go.mod
└── go.sum
```

## Architecture

This project follows a **layered architecture** pattern with clear separation of concerns:

```
┌─────────────────────────────────────────────────────────┐
│                     Controller Layer                     │
│         (HTTP handlers, request validation)             │
└────────────────────┬────────────────────────────────────┘
                     │
                     ▼
┌─────────────────────────────────────────────────────────┐
│                      Service Layer                      │
│              (Business logic, orchestration)            │
└────────────────────┬────────────────────────────────────┘
                     │
                     ▼
┌─────────────────────────────────────────────────────────┐
│                    Repository Layer                     │
│              (Data access, database operations)         │
└────────────────────┬────────────────────────────────────┘
                     │
                     ▼
┌─────────────────────────────────────────────────────────┐
│                 Infrastructure Layer                    │
│         (Database connections, external systems)        │
└─────────────────────────────────────────────────────────┘
```

### Layer Responsibilities

| Layer              | Directory                  | Responsibility                                            |
| ------------------ | -------------------------- | --------------------------------------------------------- |
| **Controller**     | `internal/controller/`     | Handles HTTP requests, validates input, formats responses |
| **Service**        | `internal/service/`        | Contains business logic, orchestrates operations          |
| **Repository**     | `internal/repository/`     | Manages data access and database operations               |
| **Infrastructure** | `internal/infrastructure/` | Database connections, external system integrations        |
| **Bootstrap**      | `internal/bootstrap/`      | Dependency injection and application initialization       |

### Dependency Flow

Dependencies flow strictly from outer layers to inner layers:

```
Controller → Service → Repository → Infrastructure
```

This ensures:

- Business logic is independent of HTTP details
- Data access is abstracted behind interfaces
- Easy testing with mock implementations
- Clear boundaries between components

## Getting Started

### Prerequisites

- Go 1.25 or higher
- PostgreSQL database
- Make (optional, for running commands)

### Installation

1. Clone the repository:

```bash
git clone <repository-url>
cd go-layered-template
```

2. Copy the environment variables template:

```bash
cp .env.example .env
```

3. Update `.env` with your database credentials:

```env
# Server Configuration
APP_PORT=8080
APP_ENV=development
APP_NAME=go-layered-template
APP_ID=1

# Database Configuration
DB_HOST=localhost
DB_PORT=5432
DB_USER=postgres
DB_PASSWORD=postgres
DB_NAME=go_layered_template
DB_SSLMODE=disable
```

4. Install dependencies:

```bash
go mod download
```

5. Run the application:

```bash
go run cmd/main.go
```

The API will be available at `http://localhost:8080`

## Usage Examples

### Adding a New Feature

To add a new feature (e.g., User management), follow these steps:

1. **Create the Repository** (`internal/repository/user.go`):

```go
package repository

type UserRepository interface {
    Create(ctx context.Context, user *User) error
    FindByID(ctx context.Context, id int64) (*User, error)
}
```

2. **Create the Service** (`internal/service/user.go`):

```go
package service

type UserService interface {
    CreateUser(ctx context.Context, req *CreateUserRequest) (*User, error)
    GetUser(ctx context.Context, id int64) (*User, error)
}
```

3. **Create the Controller** (`internal/controller/user.go`):

```go
package controller

type UserController struct {
    userService service.UserService
}

func (c *UserController) CreateUser(ctx echo.Context) error {
    // Handle request
}
```

4. **Wire Dependencies** (`internal/bootstrap/container.go`):

```go
// Add to Container struct
type Container struct {
  // ...
  UserController controller.UserController
}

// Register repo,service,controller
userRepo := repository.NewUserRepository(db)

userSvc := service.NewUserService(userRepo)

userCtrl := controller.NewUserController(userSvc)
```

5. **Register Routes** (`internal/route/api.go`):

```go
func (r *Router) setupUserRoutes() {
	r.app.POST("/user", r.container.UserController.CreateUser)
}
```

## Available Endpoints

| Method | Endpoint  | Description           |
| ------ | --------- | --------------------- |
| GET    | `/health` | Health check endpoint |

## Features

- **Clean Architecture**: Layered pattern with clear separation of concerns
- **Dependency Injection**: Centralized container for managing dependencies
- **Standardized Responses**: Consistent API response format
- **Structured Logging**: Production-ready logging with Zap
- **Graceful Shutdown**: Proper resource cleanup on termination
- **CORS Enabled**: Cross-origin resource sharing configured
- **Request ID**: Automatic request ID generation for tracing
- **Environment-based Config**: Easy configuration via environment variables

## Standard Response Format

All API responses follow a consistent format:

```json
{
  "meta": null,
  "data": null,
  "error": null,
  "message": "OK"
}
```

## License

MIT License - feel free to use this template for your projects.
