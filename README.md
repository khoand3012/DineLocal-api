# DineLocal API

A RESTful API service for the DineLocal social dining application built with Go.

## Project Structure

```
services/api/
├── main.go                 # Application entry point
├── go.mod                  # Go module dependencies
├── internal/
│   ├── config/            # Configuration management
│   │   └── config.go
│   ├── handlers/          # HTTP request handlers
│   │   ├── auth.go        # Authentication endpoints
│   │   └── health.go      # Health check endpoints
│   ├── middleware/        # HTTP middleware
│   │   ├── cors.go        # CORS headers
│   │   └── logging.go     # Request logging
│   └── models/            # Data models
│       └── user.go        # User model and types
└── bin/                   # Compiled binaries (gitignored)
```

## API Endpoints

### Health & Status

- `GET /healthz` - Health check endpoint
- `GET /api/v1` - API root information

### Authentication

#### Signup
- **POST** `/api/v1/auth/signup`
- Creates a new user account

**Request Body:**
```json
{
  "name": "John Doe",
  "email": "john@example.com",
  "password": "securepassword123"
}
```

**Response (201 Created):**
```json
{
  "user": {
    "id": "uuid-here",
    "email": "john@example.com",
    "name": "John Doe",
    "created_at": "2026-03-02T10:30:00Z"
  },
  "token": "authentication-token-here"
}
```

#### Login
- **POST** `/api/v1/auth/login`
- Authenticates an existing user

**Request Body:**
```json
{
  "email": "john@example.com",
  "password": "securepassword123"
}
```

**Response (200 OK):**
```json
{
  "user": {
    "id": "uuid-here",
    "email": "john@example.com",
    "name": "John Doe",
    "created_at": "2026-03-02T10:30:00Z"
  },
  "token": "authentication-token-here"
}
```

## Running the API

### Development

```bash
cd services/api
go run main.go
```

The API will start on `http://localhost:8080` by default.

### Build

```bash
go build -o bin/api
./bin/api
```

### Environment Variables

- `API_ADDR` - Server address (default: `:8080`)

Example:
```bash
API_ADDR=:3000 go run main.go
```

## Development Notes

### Current Implementation

- **Storage**: In-memory storage (map-based)
  - Replace with PostgreSQL/database in production
- **Authentication**: Simple token generation
  - Replace with JWT or session-based auth in production
- **Passwords**: Hashed with bcrypt
- **CORS**: Enabled for all origins (restrict in production)

### Next Steps

1. Add database integration (PostgreSQL)
2. Implement JWT-based authentication
3. Add user profile management endpoints
4. Add restaurant and check-in endpoints
5. Add social features (friends, feed, etc.)
6. Add input validation middleware
7. Add rate limiting
8. Add comprehensive error handling
9. Add tests

## Dependencies

- `github.com/google/uuid` - UUID generation
- `golang.org/x/crypto/bcrypt` - Password hashing

## Testing API Endpoints

### Using curl

**Signup:**
```bash
curl -X POST http://localhost:8080/api/v1/auth/signup \
  -H "Content-Type: application/json" \
  -d '{"name":"John Doe","email":"john@example.com","password":"password123"}'
```

**Login:**
```bash
curl -X POST http://localhost:8080/api/v1/auth/login \
  -H "Content-Type: application/json" \
  -d '{"email":"john@example.com","password":"password123"}'
```

**Health Check:**
```bash
curl http://localhost:8080/healthz
```
