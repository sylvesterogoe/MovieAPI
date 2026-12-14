# MovieAPI

# Starlet MovieAPI 🎬

A modern REST API for managing movies, users, and authentication tokens. Built with Go and PostgreSQL.


## 🚀 Overview

Starlet MovieAPI is a full-stack movie management service with optimistic concurrency control, full-text search capabilities, and JWT-based authentication.

### Key Features

- ✅ Optimistic locking for concurrent updates
- ✅ Full-text search (PostgreSQL tsvector)
- ✅ Rate limiting support
- ✅ Email notifications via SMTP
- ✅ JWT token generation and management
- ✅ Database connection pooling with pgx driver

---

## 🎯 Getting Started

### Prerequisites

- Go 1.19+
- PostgreSQL 14+
- Mailtrap or SMTP server credentials

### Installation

```bash
# Download dependencies
go mod tidy

# Build the binary
go build -o MovieAPI ./cmd/api/

# Run with default settings
./MovieAPI

# Or run with custom configuration
./MovieAPI -db-dsn "postgres://user:password@localhost:5432/movieapi"
```

### Quick Start Example

```bash
set environment variables in .env
# Start the server
go run ./cmd/api/main.go
```

---

## 🔌 API Endpoints

### Authentication Endpoints

#### Create Auth Token
```bash
POST /auth/token/create
Content-Type: application/json

{
  "tTL": 28800,      // TTL in seconds (max 7200 for auth)
  "scope": "authentication",
  "user_id": 1
}
```

**Response:**
```json
{
  "token": "3k9b4a...6f8e2d",       // base32 encoded token (26 chars)
  "expiry": "2024-12-15T10:30:00Z"  // ISO 8601 timestamp
}
```

---

### Movie Endpoints (Public)

#### Create Movie
```bash
POST /movies
Content-Type: application/json

{
  "title": "Inception",
  "year": "2010",
  "runtime": "148 mins",
  "genres": ["sci-fi", "thriller"]
}
```

**Response (201 Created):**
```json
{
  "id": 1,
  "created_at": "2024-12-15T10:30:00Z",
  "title": "Inception",
  "year": "2010",
  "runtime": 148,
  "genres": ["sci-fi", "thriller"],
  "version": 1
}
```

#### Get All Movies with Filtering
```bash
GET /movies?title=inception&genre=sci-fi&page=1&size=20
```

**Query Parameters:**
| Parameter | Type | Default | Description |
|-----------|------|---------|-------------|
| `title` | string | - | Full-text search keyword |
| `genre` | comma-separated | - | Genres to filter by (e.g., "sci-fi,thriller") |
| `sortColumn` | enum | title | Column to sort by (title/year/runtime) |
| `sortDirection` | enum | asc | Sort direction (asc/desc) |
| `page` | integer | 1 | Page number for pagination |
| `size` | integer | 20 | Items per page |

**Response (200 OK):**
```json
{
  "movies": [
    {
      "id": 1,
      "title": "Inception",
      "year": "2010",
      "runtime": 148,
      "genres": ["sci-fi", "thriller"],
      "version": 1
    },
    {
      "id": 2,
      "title": "The Matrix",
      "year": "1999",
      "runtime": 136,
      "genres": ["action", "sci-fi"],
      "version": 1
    }
  ],
  "metadata": {
    "total": 150,
    "page": 1,
    "pageSize": 20,
    "totalPages": 8
  }
}
```

#### Get Single Movie
```bash
GET /movies/1
```

**Response (200 OK):**
```json
{
  "id": 1,
  "title": "Inception",
  "year": "2010",
  "runtime": 148,
  "genres": ["sci-fi", "thriller"],
  "version": 1
}
```

#### Update Movie (Optimistic)
```bash
PUT /movies/1
Content-Type: application/json

{
  "title": "Inception - Director's Cut",
  "year": "2010",
  "runtime": 150,
  "genres": ["sci-fi", "thriller"],
  "version": 1
}
```

**Success Response (200 OK):**
```json
{
  "version": 2
}
```

**Conflict Response (409 Edit Conflict):**
```json
{
  "error": "Edit conflict: optimistic lock failed",
  "currentVersion": 2,
  "requestedVersion": 1
}
```

**Retry with correct version:**
```bash
PUT /movies/1
Content-Type: application/json

{
  "title": "Inception - Director's Cut",
  "year": "2010",
  "runtime": 150,
  "genres": ["sci-fi", "thriller"],
  "version": 2
}
```

**Updated Response (200 OK):**
```json
{
  "version": 3
}
```

#### Delete Movie
```bash
DELETE /movies/1
```

**Response (204 No Content)**: Success with no body.

---

### User Endpoints (Authenticated)

#### Create User
```bash
POST /users
Authorization: Bearer <auth_token>
Content-Type: application/json

{
  "name": "John Doe",
  "email": "john@example.com",
  "password": "SecurePassword123",
  "activated": false
}
```

**Response (201 Created):**
```json
{
  "id": 1,
  "created_at": "2024-12-15T10:30:00Z",
  "name": "John Doe",
  "email": "john@example.com",
  "activated": false,
  "version": 1
}
```

**Response (409 Duplicate Email):**
```json
{
  "error": "duplicate email already exists"
}
```

#### Get User by Email (for login)
```bash
GET /users/email/john@example.com
```

**Response (200 OK):**
```json
{
  "id": 1,
  "name": "John Doe",
  "email": "john@example.com",
  "activated": false,
  "version": 1
}
```

**Response (404 Not Found):**
```json
{
  "error": "record not found"
}
```

#### Update User (Optimistic)
```bash
PUT /users/1
Authorization: Bearer <auth_token>
Content-Type: application/json

{
  "name": "John Doe Updated",
  "email": "john.updated@example.com",
  "password_hash": "new_hash_here",
  "activated": true,
  "version": 1
}
```

**Success Response (200 OK):**
```json
{
  "version": 2
}
```

**Conflict Response (409):** Same as movie update.

---

### Error Codes

| HTTP Code | Status | Description | Example |
|-----------|--------|-------------|---------|
| `200` | OK | Successful request with data | Any successful GET/PUT |
| `201` | Created | New resource created | POST /movies, POST /users |
| `400` | Bad Request | Invalid input or parameters | Invalid movie year (future date) |
| `409` | Conflict | Optimistic lock failure | User updated record while you were editing |
| `500` | Internal Server Error | Database connection failed | Server startup error |

---


## 🔐 Environment Variables

| Variable | Required | Description |
|----------|----------|-------------|
| `STARLET_DB_DSN` | Yes | PostgreSQL connection string (include sslmode=disable) |
| `STARLET_SMTP_USERNAME` | No | Mailtrap SMTP username |
| `STARLET_SMTP_PASSWORD` | No | Mailtrap SMTP password |

### Example DSN Formats

**Simple:**
```
postgres://username:password@localhost:5432/movieapi
```

**With SSL (required for remote DBs):**
```
postgres://username:password@host.docker.internal:5432/movieapi?sslmode=require
```

**For local development (non-SSL):**
```
postgres://username:password@localhost:5432/movieapi?sslmode=disable
```

---

## 📈 Optimistic Concurrency Control

All update operations use optimistic locking with version fields. If another user modifies the record while you're updating:

```
HTTP/409 Conflict: {
  "error": "Edit conflict: optimistic lock failed",
  "currentVersion": 2,
  "requestedVersion": 1
}
```

**Retry Strategy:** Use the `currentVersion` returned and retry with updated version.

---

## 📝 License

MIT License - see [LICENSE](./LICENSE) for details.

## 👤 Author

Created by Sylvester Ogoe
