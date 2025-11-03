# 7Hunter - Authentication Service

A Go-based authentication service built with clean architecture principles, featuring user management, JWT authentication, and MongoDB integration.

## Features

- 🔐 User Authentication (Register/Login)
- 👤 User Management (CRUD operations)
- 🔑 JWT Token-based Authorization
- 🗄️ MongoDB Database
- 🏗️ Clean Architecture (Hexagonal/Ports and Adapters)
- ✅ Unit Tests with Mocks
- 🔄 Graceful Shutdown
- 📊 User Counter Service (Cron Job)
- 📮 Postman Collection for API Testing

## Tech Stack

- **Language**: Go 1.24
- **Web Framework**: Gin
- **Database**: MongoDB
- **Authentication**: JWT (golang-jwt/jwt/v5)
- **Validation**: go-playground/validator
- **Logging**: zerolog
- **Configuration**: Viper
- **Testing**: testify, stretchr

## Project Structure

```
7Hunter/
├── configs/                 # Configuration files
│   └── config.yaml         # Application configuration
├── https/                  # HTTP server setup
│   └── http.go
├── infra/                  # Infrastructure layer
│   ├── config.go           # Config initialization
│   └── database.go         # Database connections
├── internal/
│   ├── adapters/
│   │   ├── handler/        # HTTP handlers
│   │   └── repository/     # Data repositories
│   ├── core/
│   │   ├── domains/        # Domain models
│   │   ├── ports/          # Interfaces
│   │   └── services/       # Business logic
├── middleware/
│   ├── auth/               # JWT authentication
│   ├── errors/             # Error handling
│   └── graceful/           # Graceful shutdown
├── main.go                 # Application entry point
├── AuthService.postman_collection.json  # Postman API collection
└── README.md
```

## Prerequisites

- Go 1.24 or higher
- MongoDB (local or remote)
- Git
- Postman (optional, for API testing)

## Setup Instructions

### Step 1: Start Local MongoDB and Create Collection

```

### Step 1: Configure MongoDB Connection

Edit the MongoDB configuration in `/configs/config.yaml` under the `db.user` section:

```yaml
db:
  user:
    database: "local"           # Your database name
    hosts: "localhost:27017"    # MongoDB host and port
    port: 27017                 # MongoDB port
    username: root              # MongoDB username
    password: root              # MongoDB password
    authsource: admin           # Authentication database
    timeout: 10s                # Connection timeout
    connection:
      maxidle: 2                # Max idle connections
      maxopen: 20               # Max open connections
```

**Note**: Update the following fields according to your MongoDB setup:
- `database`: The name of your database
- `hosts`: MongoDB server address (format: `host:port`)
- `username`: Your MongoDB username
- `password`: Your MongoDB password
- `authsource`: Authentication database (usually `admin`)

### Step 3: Install Dependencies

```bash
go mod download
```

### Step 4: Run the Application

```bash
go run main.go
```

The service will start on port `3023` (configurable in `config.yaml`).

## API Endpoints

### Public Endpoints

#### Register User
```bash
POST /register
Content-Type: application/json

{
  "username": "john_doe",
  "email": "john@example.com",
  "password": "SecurePass123",
  "firstname": "John",
  "lastname": "Doe"
}
```

#### Login
```bash
POST /login
Content-Type: application/json

{
  "email": "john@example.com",
  "password": "SecurePass123"
}

Response:
{
  "token": "eyJhbGciOiJIUzI1NiIs..."
}
```

### Protected Endpoints (Requires JWT Token)

Add the JWT token to your requests:
```bash
Authorization: Bearer <your-jwt-token>
```

#### Get User by ID
```bash
GET /api/user/:id
```

#### Get List of Users
```bash
GET /api/users
```

#### Update User
```bash
PUT /api/user/:id
Content-Type: application/json

{
  "firstname": "John",
  "lastname": "Doe",
  "email": "newemail@example.com"
}
```

#### Delete User
```bash
DELETE /api/user/:id
```

## Postman Collection

A Postman collection is included for easy API testing: `AuthService.postman_collection.json`

### How to Use the Postman Collection

1. **Import the Collection**
   - Open Postman
   - Click `Import` button
   - Select the file `AuthService.postman_collection.json`
   - The collection will be added to your workspace

2. **Set Up Environment Variables**
   
   The collection uses global variables that are automatically set:
   - `token` - JWT token (auto-saved after login)
   - `userId` - User ID (auto-saved after register/login)

3. **Available Endpoints in Collection**

   | Endpoint | Method | Description | Auth Required |
   |----------|--------|-------------|---------------|
   | `/register` | POST | Register a new user | No |
   | `/login` | POST | Login and get JWT token | No |
   | `/fetchById` | GET | Get user by ID | Yes |
   | `/fetch all` | GET | Get all users | Yes |
   | `/edit` | PUT | Update user information | Yes |
   | `/delete` | DELETE | Delete a user | Yes |


## Configuration

All configuration is managed through `configs/config.yaml`:

- **Service**: Service name and port
- **Database**: MongoDB connection settings
- **Auth**: JWT settings (issuer, timeout, secret key)
- **Integration**: External service configurations

### Important Configuration Fields

```yaml
service:
  name: auth-service
  port: 3023

auth:
  issuer: auth-service
  timeout: 10h
  secretKey: MySignature    # Change this in production!
```

## Running Tests

```bash
# Run all tests
go test ./...

# Run tests with coverage
go test -cover ./...

# Run tests for specific package
go test ./internal/core/services/...

# Run tests with verbose output
go test -v ./...
```

## Development

### Adding New Features

1. Define the domain model in `internal/core/domains/`
2. Create the port interface in `internal/core/ports/`
3. Implement the service in `internal/core/services/`
4. Create the repository adapter in `internal/adapters/repository/`
5. Add the HTTP handler in `internal/adapters/handler/`
6. Bind routes in `https/http.go`

### Code Structure

This project follows **Clean Architecture** principles:

- **Domain Layer** (`internal/core/domains`): Business entities
- **Service Layer** (`internal/core/services`): Business logic
- **Port Layer** (`internal/core/ports`): Interfaces
- **Adapter Layer** (`internal/adapters`): External implementations
  - **Handlers**: HTTP request/response handling
  - **Repository**: Database operations
