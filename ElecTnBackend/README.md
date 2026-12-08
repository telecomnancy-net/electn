# Election Backend

A RESTful API for managing elections, candidacies, and votes built with Go and Echo framework.

## 🏗️ Project Structure

```
ElecTnBackend/
├── cmd/server/              # Application entry point
├── internal/                # Private application code
│   ├── api/                # Generated API code and OpenAPI spec
│   ├── app/                # Server setup and routing
│   ├── auth/               # Session management
│   ├── config/             # Configuration management
│   ├── database/           # Database connection
│   ├── handlers/           # HTTP request handlers
│   ├── models/             # Data models
│   └── services/           # Business logic
├── scripts/                # Utility scripts
│   ├── db.sh              # Database management
│   └── integration-test.sh # Integration testing
├── deployments/            # Docker configurations
└── generated/              # Generated files
```

## 🚀 Features

- **UUID v4**: All entities use random UUIDs for security and scalability
- **Anonymous Voting**: Hash-based voting system with no vote logs
- **OAuth2 Authentication**: Google OAuth with session management
- **RESTful API**: Complete OpenAPI 3.0 specification
- **Production Ready**: Environment-specific configurations
- **Comprehensive Testing**: Unit and integration tests

## 🛠️ Getting Started

### Prerequisites

- Go 1.24.6+
- PostgreSQL 15+
- Docker (optional)

### Development

```bash
# Clone and build
git clone <repository>
cd elect-tn-backend
go mod tidy

# Set environment variables
export APP_MODE=development
export DATABASE_URL="postgres://user:password@localhost/elections_dev?sslmode=disable"

# Run tests
go test ./...

# Run server
go run ./cmd/server
```

### Using Docker

```bash
# Build and run with Docker Compose
docker-compose up --build

# Run tests in container
docker-compose -f docker-compose.test.yml up --build --abort-on-container-exit
```

## 📝 API Documentation

The API follows OpenAPI 3.0 specification. To view the documentation:

```bash
# Generate API code
./generate.sh

# View spec
cat api/openapi.yml
```

## 🔒 Security Features

- **Anonymous Voting**: Uses SHA-256 hashing for voter identification
- **No Vote Logs**: No detailed vote tracking, only counts
- **Session Management**: Secure session handling with gorilla/sessions
- **Role-Based Access**: Admin and user roles with proper authorization
- **UUID Security**: No sequential IDs to prevent enumeration

## 🧪 Testing

The service tests run against a dedicated PostgreSQL database. Create it once:

```bash
# From the dev Postgres container
docker exec electTN-postgres-dev psql -U electTN -d electTN -c "CREATE DATABASE electtn_test"
```

Then run:

```bash
# ./... walks the root-owned postgres_data/ directory, so target packages explicitly
go test ./cmd/... ./internal/... -count=1

# Verbose service tests
go test ./internal/services -v -count=1

# Point the suite at another instance (the database name must contain "test")
TEST_DATABASE_URL="postgres://user:pass@localhost:5432/electtn_test?sslmode=disable" \
  go test ./internal/services -v
```

Tests are skipped when PostgreSQL is unreachable, and the suite refuses to run
against a database whose name does not contain `test` to avoid wiping dev data.
`scripts/integration-test.sh` exercises the HTTP API against a running server.

## 🚦 Environment Variables

| Variable | Required | Development Default | Description |
|----------|----------|-------------------|-------------|
| `APP_MODE` | Yes | `development` | Application mode (`development`/`production`) |
| `SESSION_SECRET` | Production | `dev-secret-key-change-in-production` | Session signing/encryption key (at least 32 characters in production) |
| `DATABASE_URL` | Production | `postgres://...` | PostgreSQL connection string |
| `GOOGLE_CLIENT_ID` | Production | - | Google OAuth client ID |
| `GOOGLE_CLIENT_SECRET` | Production | - | Google OAuth client secret |
| `ALLOWED_ORIGINS` | Production | `http://localhost:*` | Comma-separated list of allowed CORS origins |
| `APP_URL` | Production | `http://localhost:5173/` | Frontend URL the browser is redirected to after login |
| `PORT` | No | `8080` | Server port |
| `SMTP_HOST` | Production | - | SMTP server. Empty in development logs emails instead of sending them. |
| `SMTP_PORT` | No | `587` | SMTP port |
| `SMTP_USERNAME` / `SMTP_PASSWORD` | No | - | SMTP credentials, set together |
| `SMTP_FROM` | Production | `ElectTN <no-reply@localhost>` | Sender address (`Name <address>`) |
| `SMTP_ENCRYPTION` | No | `starttls` | `starttls`, `tls` (port 465) or `none` (development only) |
| `MAIL_TIMEZONE` | No | `Africa/Tunis` | IANA time zone used in announcement emails |

After a successful OAuth login the backend only establishes the session and
redirects to `APP_URL`. Point it at the frontend (for example
`https://app.example.com/`), never at `/auth/me` or `/auth/callback`.

## 📦 API Endpoints

### Authentication
- `GET /auth/google` - Start OAuth2 flow
- `POST /auth/callback` - OAuth2 callback
- `POST /auth/logout` - Logout user
- `GET /auth/me` - Get current user

### Elections
- `GET /elections` - List all elections
- `POST /elections` - Create new election (admin)
- `GET /elections/{id}` - Get election details
- `PUT /elections/{id}` - Update election (admin)
- `DELETE /elections/{id}` - Delete election (admin)
- `POST /elections/{id}/open` - Open/close election (admin)

### Candidacies
- `GET /elections/{id}/candidacies` - List candidates
- `POST /elections/{id}/candidacies` - Submit candidacy
- `DELETE /elections/{id}/candidacies/{id}` - Withdraw candidacy

### Voting
- `POST /elections/{id}/vote` - Cast vote
- `GET /elections/{id}/results` - Get results (admin)
- `GET /elections/{id}/live` - Get live results (if enabled)

## 🏛️ Architecture

The application follows a clean architecture pattern:

1. **cmd/**: Entry points for different applications
2. **pkg/**: Reusable library code organized by domain
3. **internal/**: Application-specific private code
4. **api/**: API specifications and generated code
5. **test/**: Integration and e2e tests

## 📄 License

[License name here]

## 🤝 Contributing

[Contributing guidelines here]