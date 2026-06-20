# rest-api-example

A Go REST API for managing **events** and **users**, backed by SQLite. This project is a sample from a Udemy Go course and demonstrates layered architecture, JWT authentication, and Gin routing.

Licensed under the [Apache License 2.0](LICENSE).

## Tech stack

| Component | Library |
|-----------|---------|
| Language | Go 1.26+ |
| HTTP framework | [Gin](https://github.com/gin-gonic/gin) |
| Database | SQLite3 via [go-sqlite3](https://github.com/mattn/go-sqlite3) |
| Authentication | JWT via [golang-jwt/jwt/v5](https://github.com/golang-jwt/jwt) |

## Project structure

```
rest-api/
├── main.go              # Entry point
├── server/              # HTTP handlers, routes, Gin setup
├── service/             # Business logic + Authenticate middleware
├── repository/          # SQLite data access
├── models/              # Event, User structs
├── utils/               # JWT, hashing, logging
├── db/                  # DB init + schema
├── api-test/            # .http files for manual testing
└── api-plan.md          # Full API specification (including planned endpoints)
```

## Getting started

### Prerequisites

- Go 1.26 or later
- CGO enabled (required by `go-sqlite3`)

### Run the server

```bash
go run .
```

The server starts on **http://localhost:8080**. On first run, a SQLite database file **`api.db`** is created automatically in the project root.

Press `Ctrl+C` to stop the server. It handles `SIGINT` and `SIGTERM` with a 5-second graceful shutdown timeout.

## Authentication

Protected routes require a JWT obtained from `POST /login`.

1. Register a user with `POST /signup`
2. Log in with `POST /login` — the response includes a `token`
3. Send the token on protected requests:

```
Authorization: Bearer <token>
```

The `Authenticate` middleware in `service/authorizer_service.go` validates the token via `utils/jwt.go`. On success, `login` and `userId` are stored in the Gin context for downstream handlers.

> **Dev note:** The JWT signing key is hardcoded in `utils/jwt.go`. Do not use this in production.

## API endpoints

| Method | Path | Auth | Description |
|--------|------|------|-------------|
| GET | `/` | No | Welcome message |
| GET | `/events` | No | List all events |
| GET | `/events/:id` | No | Get event by ID |
| POST | `/events` | JWT | Create event |
| PUT | `/events` | No | Update event (legacy route) |
| PUT | `/events/:id` | JWT | Update event by ID |
| DELETE | `/events/:id` | JWT | Delete event |
| GET | `/users` | No | List all users |
| GET | `/users/:id` | No | Get user by ID |
| PUT | `/users/:id` | No | Update user |
| DELETE | `/users/:id` | No | Delete user |
| POST | `/signup` | No | Register a new user |
| POST | `/login` | No | Authenticate and receive a JWT |

### Roadmap

The following endpoints are described in [api-plan.md](api-plan.md) but not yet implemented:

- `POST /events/:id/register` — register a user for an event
- `DELETE /events/:id/register` — cancel event registration

## Example requests

### Register and log in

```bash
curl -X POST http://localhost:8080/signup \
  -H "Content-Type: application/json" \
  -d '{"Name":"Alice","Login":"alice@example.com","Password":"1234"}'

curl -X POST http://localhost:8080/login \
  -H "Content-Type: application/json" \
  -d '{"Login":"alice@example.com","Password":"1234"}'
```

### Create an event (authenticated)

```bash
curl -X POST http://localhost:8080/events \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer <token>" \
  -d '{
    "Name": "Go Meetup",
    "Description": "Monthly Go user group",
    "Location": "Community Center",
    "dateTime": "2026-06-06T08:34:00.000Z"
  }'
```

### Request body shapes

**User** (`POST /signup`, `PUT /users/:id`):

```json
{
  "Name": "Alice",
  "Login": "alice@example.com",
  "Password": "1234"
}
```

**Event** (`POST /events`, `PUT /events`, `PUT /events/:id`):

```json
{
  "Name": "Go Meetup",
  "Description": "Monthly Go user group",
  "Location": "Community Center",
  "dateTime": "2026-06-06T08:34:00.000Z"
}
```

The `dateTime` field must be ISO 8601 format.

## Manual testing

HTTP request files for IDE-based testing are in the [api-test/](api-test/) directory:

- [api-test/events-test.http](api-test/events-test.http)
- [api-test/users-test.http](api-test/users-test.http)

These work with the VS Code REST Client extension or JetBrains HTTP Client.
