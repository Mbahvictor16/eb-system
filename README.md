# Event Booking API

A small REST API for creating and browsing events, managing event registrations, and creating user accounts. The server is written in Go, uses Gin for HTTP routing, and stores data in a local SQLite database.

## What it does

- Lists events and returns an event by ID without requiring a login.
- Lets users sign up and log in.
- Lets authenticated users create events and register for or cancel their registration for an event.
- Restricts event updates and deletion to the user who created the event.

## Run locally

The Go version declared by this module is `1.27.4`.

```sh
go run .
```

The server listens on `:8080`. At startup it opens or creates `api.db` in the process working directory and creates the `users`, `events`, and `registrations` tables if they do not exist. There are no environment-variable settings for the port, database path, or JWT key in the current implementation.

## API

All request and response bodies are JSON. Event `dateTime` values should use an RFC 3339 timestamp, for example `2025-01-01T15:30:00Z`.

| Method | Path | Auth | Purpose |
| --- | --- | --- | --- |
| `POST` | `/signup` | No | Create an account from `email` and `password`. |
| `POST` | `/login` | No | Verify credentials and return a signed JWT. |
| `GET` | `/events` | No | List events. |
| `GET` | `/events/:id` | No | Fetch one event. |
| `POST` | `/events` | Yes | Create an event owned by the logged-in user. |
| `PUT` | `/events/:id` | Yes, owner | Replace an event's name, description, location, and date/time. |
| `DELETE` | `/events/:id` | Yes, owner | Delete an event. |
| `POST` | `/events/:id/register` | Yes | Register the logged-in user for an event. |
| `DELETE` | `/events/:id/register` | Yes | Cancel the logged-in user's registration. |

### Authentication

Log in to receive a token, then send that token in the `Authorization` header on protected requests. The middleware currently expects the **raw JWT** in the header, without a `Bearer ` prefix.

```http
POST /login
Content-Type: application/json

{
  "email": "person@example.com",
  "password": "your-password"
}
```

A successful login response contains a `token` field:

```json
{
  "message": "Login successful!",
  "token": "<jwt>"
}
```

Example authenticated event creation:

```http
POST /events
Authorization: <jwt>
Content-Type: application/json

{
  "name": "Community meetup",
  "description": "An evening for local makers",
  "location": "Town Hall",
  "dateTime": "2025-01-01T15:30:00Z"
}
```

The `api-test/` directory contains ready-to-send HTTP request examples. The tokens currently embedded in some of those files are old and expire; sign in again and replace them with the latest login token.

## Data model

- **users** stores a unique email and a bcrypt password hash.
- **events** stores event details and the ID of the user who created the event.
- **registrations** links a user ID to an event ID.

The models use `database/sql` with SQLite and parameterized SQL statements. The schema is created at startup with `CREATE TABLE IF NOT EXISTS`; there is no separate migration system yet.

## Structure

```text
main.go          Starts the database and Gin server
db/             SQLite connection and table creation
models/         User and event data operations
routes/         HTTP handlers and route registration
middlewares/    JWT authentication middleware
utils/          Password hashing and JWT helpers
api-test/       Example HTTP requests
```

## Technical decisions

- **Gin for HTTP:** provides routing, JSON binding, middleware, and response helpers with little application scaffolding.
- **SQLite for persistence:** keeps local development self-contained and avoids requiring a separate database service. The database file is created on first run.
- **Direct SQL through `database/sql`:** keeps queries and table definitions visible in this small API, without adding an ORM. SQL placeholders pass values separately from query text, and write operations prepare statements before execution.
- **bcrypt for passwords:** passwords are hashed before storage and checked against the stored hash at login. The current bcrypt cost is 14.
- **Signed JWTs for authentication:** login issues an HMAC-SHA256 token with the user ID and email, expiring after two hours. The middleware verifies it and makes the user ID available to protected handlers.
- **Ownership checks in event handlers:** only the event creator may update or delete that event. Event reads remain public; event creation and registration require authentication.

## Current configuration notes

The JWT signing key is currently a constant in `utils/jwt.go`, and the server port and SQLite path are hard-coded in the application. Before deploying this beyond local development, move those settings to deployment-provided configuration and use a private signing key. Protected requests must follow the raw JWT header format described above unless the middleware is changed.


