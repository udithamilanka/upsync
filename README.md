# Upsync - Go REST API with User Authentication

A production-ready REST API built with Go, featuring user authentication, clean architecture, and OOP principles.

## Tech Stack

- **Framework**: Gin (v1.9.1)
- **Database**: PostgreSQL
- **Database Library**: database/sql (Go standard library)
- **Authentication**: JWT access tokens + refresh tokens
- **Password Hashing**: bcrypt

## Architecture

The project follows clean architecture principles with clear separation of concerns:

```
├── cmd/api/              # Application entry point
├── internal/
│   ├── config/          # Configuration management
│   ├── domain/          # Domain models & interfaces
│   ├── repository/      # Data access layer
│   ├── service/         # Business logic layer
│   ├── handler/         # HTTP handlers
│   ├── middleware/      # HTTP middleware
│   ├── util/            # Utility functions
│   └── database/        # Database setup & migrations
└── pkg/errors/          # Custom error types
```

### OOP Principles Applied

1. **Encapsulation**: Each layer encapsulates its responsibilities
2. **Abstraction**: Repository and service interfaces define contracts
3. **Dependency Injection**: Components receive dependencies via constructors
4. **Single Responsibility**: Each component has one clear purpose
5. **Interface Segregation**: Small, focused interfaces

## Prerequisites

- Go 1.18 or higher
- PostgreSQL 12 or higher

## Setup

### 1. Clone the repository

```bash
cd /path/to/upsync
```

### 2. Configure environment variables

Copy the example environment file:

```bash
cp .env.example .env
```

Edit `.env` with your database credentials:

```env
SERVER_PORT=:8080
GIN_MODE=debug
DATABASE_URL=postgres://username:password@localhost:5432/upsync?sslmode=disable
JWT_SECRET=your-super-secret-key-change-in-production-minimum-32-characters
JWT_ACCESS_TOKEN_DURATION=15m
JWT_REFRESH_TOKEN_DURATION=168h
BCRYPT_COST=12
```

### 3. Create the database

```bash
createdb upsync
```

Or using psql:

```sql
CREATE DATABASE upsync;
```

### 4. Run database migrations

Execute the SQL migration files in order:

```bash
psql -U your_username -d upsync -f internal/database/migrations/001_create_users.sql
psql -U your_username -d upsync -f internal/database/migrations/002_create_refresh_tokens.sql
```

### 5. Install dependencies

```bash
go mod download
```

### 6. Build and run the application

```bash
# Build
go build -o bin/api ./cmd/api

# Run
./bin/api
```

Or run directly:

```bash
go run cmd/api/main.go
```

The server will start on `http://localhost:8080`

## API Endpoints

### Public Endpoints

#### Register a new user
```http
POST /api/v1/auth/register
Content-Type: application/json

{
  "email": "user@example.com",
  "password": "securepassword123"
}
```

Response:
```json
{
  "success": true,
  "data": {
    "access_token": "eyJhbGciOiJIUzI1NiIs...",
    "refresh_token": "550e8400-e29b-41d4-a716-446655440000",
    "user": {
      "id": 1,
      "email": "user@example.com",
      "created_at": "2025-12-07T10:00:00Z",
      "updated_at": "2025-12-07T10:00:00Z"
    }
  }
}
```

#### Login
```http
POST /api/v1/auth/login
Content-Type: application/json

{
  "email": "user@example.com",
  "password": "securepassword123"
}
```

Response: Same as register

#### Refresh access token
```http
POST /api/v1/auth/refresh
Content-Type: application/json

{
  "refresh_token": "550e8400-e29b-41d4-a716-446655440000"
}
```

Response: Same as register (with new tokens)

#### Logout
```http
POST /api/v1/auth/logout
Content-Type: application/json

{
  "refresh_token": "550e8400-e29b-41d4-a716-446655440000"
}
```

Response:
```json
{
  "success": true,
  "message": "Logged out successfully"
}
```

### Protected Endpoints

#### Get current user profile
```http
GET /api/v1/users/me
Authorization: Bearer <access_token>
```

Response:
```json
{
  "success": true,
  "data": {
    "id": 1,
    "email": "user@example.com",
    "created_at": "2025-12-07T10:00:00Z",
    "updated_at": "2025-12-07T10:00:00Z"
  }
}
```

### Health Check

```http
GET /health
```

Response:
```json
{
  "status": "healthy"
}
```

## Authentication Flow

### 1. Register/Login
- User provides email and password
- Password is hashed with bcrypt (cost 12)
- JWT access token generated (15 min expiry)
- Refresh token UUID generated (7 day expiry)
- Refresh token stored in database
- Both tokens returned to client

### 2. Access Protected Endpoints
- Client sends access token in Authorization header: `Bearer <token>`
- Middleware validates JWT signature and expiry
- User ID extracted from token claims
- Request proceeds to handler

### 3. Token Refresh
- Client sends refresh token
- Server validates token in database (not revoked, not expired)
- Old refresh token is revoked
- New access token + refresh token generated
- New tokens returned to client

### 4. Logout
- Client sends refresh token
- Server revokes token in database
- Client discards access token

## Security Features

- **Password Hashing**: bcrypt with cost factor 12
- **JWT Security**: HS256 signing, appropriate expiry times
- **Refresh Token Security**: Database-backed for revocation, token rotation on refresh
- **SQL Injection Prevention**: Parameterized queries via database/sql
- **Input Validation**: Email and password validation using validator/v10

## Project Structure Details

### Domain Layer (`internal/domain/`)
Defines core business entities and interfaces. No dependencies on other layers.

### Repository Layer (`internal/repository/postgres/`)
Implements data access logic. Uses database/sql for PostgreSQL operations.

### Service Layer (`internal/service/`)
Contains business logic. Orchestrates repositories and applies business rules.

### Handler Layer (`internal/handler/`)
HTTP request/response handling. Validates input and calls services.

### Middleware (`internal/middleware/`)
JWT validation and other cross-cutting concerns.

## Development

### Running tests
```bash
go test ./...
```

### Building for production
```bash
CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o bin/api ./cmd/api
```

## Error Handling

The API uses custom error types with appropriate HTTP status codes:

- `INVALID_CREDENTIALS` (401): Wrong email or password
- `UNAUTHORIZED` (401): Missing or invalid authorization
- `USER_EXISTS` (409): Email already registered
- `INVALID_TOKEN` (401): Invalid or expired token
- `USER_NOT_FOUND` (404): User not found
- `INVALID_INPUT` (400): Invalid request data
- `INTERNAL_SERVER_ERROR` (500): Unexpected server error
- `TOKEN_REVOKED` (401): Refresh token has been revoked
- `TOKEN_EXPIRED` (401): Refresh token has expired

## Database Schema

### Users Table
```sql
CREATE TABLE users (
    id BIGSERIAL PRIMARY KEY,
    email VARCHAR(255) UNIQUE NOT NULL,
    password_hash VARCHAR(255) NOT NULL,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
);
```

### Refresh Tokens Table
```sql
CREATE TABLE refresh_tokens (
    id BIGSERIAL PRIMARY KEY,
    user_id BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    token VARCHAR(255) UNIQUE NOT NULL,
    expires_at TIMESTAMP NOT NULL,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    revoked BOOLEAN NOT NULL DEFAULT FALSE,
    revoked_at TIMESTAMP
);
```

## Production Considerations

1. **Environment Variables**: Use secure secret management in production
2. **HTTPS**: Always use HTTPS in production
3. **Rate Limiting**: Add rate limiting on auth endpoints
4. **CORS**: Configure CORS appropriately for your frontend
5. **Logging**: Add structured logging for better observability
6. **Monitoring**: Add metrics and health checks
7. **Database**: Use connection pooling and prepared statements

## License

MIT
