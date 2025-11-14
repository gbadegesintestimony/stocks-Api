# Stocks API

A RESTful API for managing stock information built with Go, Gin, and PostgreSQL.

## Features

- Create, read, update, and delete stocks
- PostgreSQL database integration
- RESTful API endpoints
- Environment-based configuration

## Prerequisites

- Go 1.24.4 or higher
- PostgreSQL installed and running
- Git

## Installation

1. Clone the repository:

```bash
git clone <repository-url>
cd stocks-api
```

2. Install dependencies:

```bash
go mod download
```

3. Set up environment variables:

```bash
cp .env.example .env
```

Then edit `.env` with your database credentials:

```
DB_HOST=localhost
DB_USER=postgres
DB_PASSWORD=your_password
DB_NAME=stocksdb
DB_PORT=5432
DB_SSLMODE=disable
```

4. Create the database:

```bash
createdb stocksdb
```

5. Run the application:

```bash
go run ./cmd/
```

The server will start on `http://localhost:8080`

## API Endpoints

### Create a Stock

```
POST /api/stocks
Content-Type: application/json

{
  "name": "Apple Inc.",
  "price": 150.25,
  "company": "AAPL"
}
```

### Get All Stocks

```
GET /api/stocks
```

### Get a Single Stock

```
GET /api/stocks/:id
```

### Update a Stock

```
PUT /api/stocks/:id
Content-Type: application/json

{
  "name": "Apple Inc.",
  "price": 155.50,
  "company": "AAPL"
}
```

### Delete a Stock

```
DELETE /api/stocks/:id
```

## Project Structure

```
.
├── cmd/
│   └── main.go           # Application entry point
├── config/
│   └── config.go         # Configuration management
├── database/
│   └── database.go       # Database connection
├── handlers/
│   └── handlers.go       # HTTP request handlers
├── models/
│   └── models.go         # Data models
├── routes/
│   └── routes.go         # Route definitions
├── go.mod
├── go.sum
├── .env.example          # Environment variables template
├── .gitignore
└── README.md
```

## Technologies

- **Go** - Programming language
- **Gin** - Web framework
- **GORM** - ORM library
- **PostgreSQL** - Database
- **godotenv** - Environment variable management

## License

MIT License
