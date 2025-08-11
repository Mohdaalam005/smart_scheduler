## Smart Scheduler (Go + Gin + PostgreSQL)

A meeting scheduling API using Go 1.21+, Gin, PostgreSQL, GORM. Implements `/schedule`, `/users`, `/events` with clean architecture.

### Prerequisites
- Go 1.21+
- PostgreSQL 12+

### Quick Start

1. **Create Database**
   
   Create a database named `smart_scheduler` in pgAdmin or using psql:
   ```sql
   CREATE DATABASE smart_scheduler;
   ```

2. **Configure Database Connection**
   
   Edit `config.env` file with your PostgreSQL settings:
   ```env
   DB_HOST=localhost
   DB_PORT=5432
   DB_USER=postgres
   DB_PASSWORD=your_actual_password
   DB_NAME=smart_scheduler
   DB_SSLMODE=disable
   APP_PORT=8080
   ```

3. **Start the Application**
   
   The app will automatically:
   - Connect to your existing database
   - Create UUID extension
   - Create tables using GORM AutoMigrate
   - Seed initial data if tables are empty

   **Windows PowerShell:**
   ```powershell
   go run ./cmd/app
   ```

   **Linux/macOS:**
   ```bash
   go run ./cmd/app
   ```

### Database Setup

The application uses GORM AutoMigrate to automatically create tables and schema. You just need to create the database first!

**What happens on startup:**
1. Connects to PostgreSQL using credentials from `config.env`
2. Creates UUID extension if needed
3. Runs GORM AutoMigrate to create/update tables
4. Seeds initial data if tables are empty

### API

- GET `/healthz` → `{ "status": "ok" }`
- GET `/users`
- GET `/events?user_id=<uuid>&start=<rfc3339>&end=<rfc3339>`
- POST `/schedule`

#### Schedule Request
```json
{
  "participants": ["<uuid>", "<uuid>"],
  "start": "2025-01-02T08:00:00Z",
  "end": "2025-01-02T17:00:00Z",
  "duration_min": 30,
  "title": "Planning"
}
```

#### Schedule Response
```json
{
  "start": "2025-01-02T10:00:00Z",
  "end": "2025-01-02T10:30:00Z",
  "score": 25
}
```

Notes:
- All times are UTC; use ISO8601 (RFC3339) format.
- Scoring favors earlier slots, adds buffer and working-hours points.

### Seed Data

The app automatically creates:
- **3 Users**: Alice, Bob, Carol
- **3 Sample Events**: Various meetings scheduled for tomorrow

### Tests

```bash
go test ./...
```

### Postman

Import `postman_collection.json` and update variables for base URL.

### Project Structure

```
/cmd/app/main.go
/internal/config
/internal/database
/internal/models
/internal/repository
/internal/service
/internal/handler
/internal/routes
/pkg/utils
config.env                    # Database configuration
```

### Environment Variables

The app loads configuration from `config.env` file or system environment variables:

| Variable | Default | Description |
|----------|---------|-------------|
| `DB_HOST` | localhost | PostgreSQL host |
| `DB_PORT` | 5432 | PostgreSQL port |
| `DB_USER` | postgres | Database user |
| `DB_PASSWORD` | - | Database password (required) |
| `DB_NAME` | smart_scheduler | Database name |
| `DB_SSLMODE` | disable | SSL mode |
| `APP_PORT` | 8080 | Application port |

### License
MIT


