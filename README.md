# TimeSense API

A schedule management system that allows users to book and manage appointments.

## Overview

TimeSense is a Go-based backend service that provides gRPC/ConnectRPC APIs for appointment scheduling, calendar management, and user authentication. It supports recurring appointments, conflict detection, and concurrent access handling.

## Tech Stack

- **Language:** Go 1.22+
- **API Protocol:** gRPC with ConnectRPC (HTTP/2)
- **Database:** PostgreSQL with SQLC for type-safe queries
- **Cache:** Redis for session management and caching
- **Migrations:** golang-migrate
- **Validation:** Protovalidate (Buf)

## Project Structure

```
timesense_api/
├── api/                    # HTTP handlers and server setup
├── db/
│   ├── migrations/         # Database migration files
│   ├── queries/            # SQL queries for sqlc
│   └── sqlc/               # Generated Go database code
├── internal/               # Domain logic
│   ├── appointments/       # Appointment domain
│   ├── calendars/          # Calendar domain
│   └── users/              # User domain
├── interceptors/           # gRPC interceptors (auth, logging, recovery)
├── pb/                     # Generated protobuf Go code
├── proto/                  # Protobuf definitions
├── utils/                  # Shared utilities (config, tokens, etc.)
└── main.go                 # Application entry point
```

## Features

### Core Features
- **User Management:** Create users, login with JWT authentication
- **Calendar Management:** CRUD operations for calendars with time slots
- **Appointment Scheduling:** Create, update, delete, and list appointments
- **Slot Availability:** Get available time slots for calendars and appointments

### Advanced Features
- **Recurring Appointments:** Support for weekly and monthly recurrence patterns
- **Conflict Detection:** Prevents overlapping appointments within the same calendar
- **Concurrent Access:** Redis-based caching and database transactions for consistency
- **Input Validation:** Protobuf-based validation with Buf

## Prerequisites

- Go 1.22 or higher
- PostgreSQL 14+
- Redis 7+
- Buf CLI (for protobuf generation)

## Setup

### 1. Clone the Repository

```bash
git clone https://github.com/MaraSystems/timesense.git
cd timesense_api
```

### 2. Install Dependencies

```bash
go mod download
```

### 3. Configure Environment

Create an `app.env` file in the root directory:

```env
DB_DRIVER=postgres
DB_SOURCE=postgresql://root:secret@localhost:5432/timesense?sslmode=disable
CACHE_SOURCE=localhost:6379
SERVER_ADDRESS=0.0.0.0:8080
ACCESS_SECRET_KEY=your-secret-key-at-least-32-characters
ACCESS_DURATION=1h
CLIENT_ORIGIN=http://localhost:3000
```

### 4. Set Up Database

```bash
# Setup Postgres and Redis
make postres
make redis

# Create the database
make createdb

# Run migrations
make migrateup
```

### 5. Run the Server

```bash
go run main.go
```

Or use the Makefile:

```bash
make run
```

## API Endpoints

### User Service
| Method | Endpoint | Description |
|--------|----------|-------------|
| CreateUser | /timesense.v1.TimeSenseService/CreateUser | Create a new user |
| GetUser | /timesense.v1.TimeSenseService/GetUser | Get user by ID |
| Login | /timesense.v1.TimeSenseService/Login | Authenticate user |

### Calendar Service
| Method | Endpoint | Description |
|--------|----------|-------------|
| CreateCalendar | /timesense.v1.TimeSenseService/CreateCalendar | Create a calendar |
| GetCalendar | /timesense.v1.TimeSenseService/GetCalendar | Get calendar by ID |
| UpdateCalendar | /timesense.v1.TimeSenseService/UpdateCalendar | Update calendar |
| DeleteCalendar | /timesense.v1.TimeSenseService/DeleteCalendar | Delete calendar |
| ListCalendars | /timesense.v1.TimeSenseService/ListCalendars | List user's calendars |
| GetCalendarSlots | /timesense.v1.TimeSenseService/GetCalendarSlots | Get available slots |

### Appointment Service
| Method | Endpoint | Description |
|--------|----------|-------------|
| CreateAppointment | /timesense.v1.TimeSenseService/CreateAppointment | Create appointment |
| GetAppointment | /timesense.v1.TimeSenseService/GetAppointment | Get appointment |
| UpdateAppointment | /timesense.v1.TimeSenseService/UpdateAppointment | Update appointment |
| DeleteAppointment | /timesense.v1.TimeSenseService/DeleteAppointment | Delete appointment |
| ListAppointments | /timesense.v1.TimeSenseService/ListAppointments | List appointments |
| GetAppointmentSlots | /timesense.v1.TimeSenseService/GetAppointmentSlots | Get appointment slots |

## Development

### Generate Protobuf Code

```bash
make proto
# or
buf generate
```

### Generate SQLC Code

```bash
make sqlc
# or
sqlc generate
```

### Run Tests

```bash
make test
# or
go test ./...
```

### Database Migrations

```bash
make migrateup    # Apply migrations
make migratedown  # Rollback migrations
```

## Makefile Commands

| Command | Description |
|---------|-------------|
| `make run` | Run the server |
| `make test` | Run all tests |
| `make proto` | Generate protobuf code |
| `make sqlc` | Generate sqlc code |
| `make migrateup` | Apply database migrations |
| `make migratedown` | Rollback migrations |

## Architecture

### Clean Architecture
The project follows a layered architecture:
- **API Layer:** HTTP/gRPC handlers, request validation, response formatting
- **Domain Layer:** Business logic, domain models, use cases
- **Data Layer:** Database operations via sqlc, Redis caching

### Dependency Flow
```
API Layer → Domain Layer → Data Layer
```

### Key Patterns
- **Repository Pattern:** Database access via sqlc-generated interfaces
- **Dependency Injection:** Handlers receive dependencies through constructors
- **Interceptors:** Cross-cutting concerns (auth, logging, recovery, validation)

## License

MIT License