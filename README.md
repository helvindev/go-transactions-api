# Go Transactions API

A Go-based REST API for transaction management with account registration, authentication, balance top-up, payment, and transfer operations.

## Project Overview

This API is built with:

- **Gin** for HTTP routing
- **GORM** for ORM and database access
- **JWT** for authentication
- **Service-Repository pattern** for clean architecture
- **Middleware** for CORS and authentication
- **MySQL compatible** database support via migration and SQL dump

## Repository Structure

```
go-transactions-api/
├── config/              # Database configuration and environment loader
├── handlers/            # HTTP handlers for API endpoints
├── middleware/          # Gin middleware for auth and CORS
├── migrations/          # Database migration scripts
├── models/              # Request/response DTOs and domain models
├── repositories/        # Database access layer
├── routes/              # Route registration
├── services/            # Business logic layer
├── utils/               # Helpers (JWT, errors, validation)
├── tests/               # Handler tests and sample test cases
├── postman_collection.json # Postman collection for API testing
├── transactions_db.sql  # SQL dump for database schema/data
├── main.go              # Application entry point
├── go.mod               # Go module definition
└── .env.example         # Example environment variables
```

## Features

- User registration with UUID
- Login with JWT access token
- Balance top-up
- Payment and transfer operations
- Transaction history retrieval
- Protected API routes with authentication middleware
- CORS enabled for cross-origin access
- Structured error responses

## Installation

### Clone the Repository from GitHub

```bash
git clone https://github.com/helvindev/go-transactions-api.git
cd go-transactions-api
```

### Setup Steps

1. Download Go dependencies:

```bash
go mod download
```

3. Create your `.env` file based on `.env.example`:

```bash
copy .env.example .env
```

4. Update `.env` values for your environment.

## Database Setup

### Using MySQL

Create the database first:

```sql
CREATE DATABASE transactions_db CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci;
```

Then import the SQL schema if needed:

```bash
mysql -u root -p transactions_db < transactions_db.sql
```

## Running the Application

Run the API server:

```bash
go run main.go
```

Open your browser or API client at:

```
http://localhost:8080
```

## Import Postman Collection

Import `postman_collection.json` into Postman to test the API endpoints.

Steps:

1. Open Postman
2. Click `Import`
3. Select `postman_collection.json`
4. Run the collection requests

## API Endpoints

Use these endpoints after starting the server:

- `POST /register` - Register new user
- `POST /login` - User login
- `POST /topup` - Top-up balance
- `POST /pay` - Make a payment
- `POST /transfer` - Transfer funds
- `GET /transactions` - Get transaction history
- `PUT /profile` - Update profile

## Testing

Run handler tests only:

```bash
go test ./tests/handlers -v
```

## Notes

- Ensure the `JWT_SECRET` value in `.env` matches the secret used by the API.
- If you use MySQL, make sure the database user has access to the selected database.