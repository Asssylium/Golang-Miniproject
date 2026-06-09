# Golang Capstone: Microservices User, Team & Asset Management

A production-ready microservices system built with Go, implementing user authentication, team management, and digital asset organization with granular access control.

## 🏗️ Architecture

The system consists of 5 microservices:

1. **API Gateway** (Port 8080) - Single entry point, JWT validation, routing
2. **Auth Service** (Port 8081) - User registration, login, JWT management
3. **Team Service** (Port 8082) - Team creation, member/manager management
4. **Asset Service** (Port 8083) - Folder/note CRUD, sharing, permissions
5. **Worker Service** (Port 8084) - Async bulk operations (CSV import)

### Tech Stack

- **Language**: Go 1.22+
- **API**: REST with JSON
- **Databases**: PostgreSQL (3 separate DBs)
- **Cache**: Redis
- **Message Queue**: RabbitMQ
- **Authentication**: JWT tokens

## 🚀 Quick Start

### Prerequisites

- Go 1.22 or higher
- Docker & Docker Compose
- Make (optional but recommended)

### Setup

1. **Clone the repository**
```bash
git clone <repo-url>
cd golang-capstone
```

2. **Copy environment configuration**
```bash
copy .env.example .env
# Edit .env with your configuration if needed
```

3. **Start infrastructure services**
```bash
make docker-up
```

This starts:
- PostgreSQL (Auth DB on 5432, Team DB on 5433, Asset DB on 5434)
- Redis (6379)
- RabbitMQ (5672, Management UI on 15672)

4. **Run database migrations**
```bash
make migrate-up
```

5. **Start the services** (in separate terminals)
```bash
# Terminal 1
make run-auth

# Terminal 2
make run-team

# Terminal 3
make run-asset

# Terminal 4
make run-worker

# Terminal 5
make run-gateway
```

6. **Test the API**
```bash
# Register a user
curl -X POST http://localhost:8080/api/v1/auth/register \
  -H "Content-Type: application/json" \
  -d "{\"username\":\"john\",\"email\":\"john@example.com\",\"password\":\"secret123\",\"role\":\"manager\"}"
```

## 📁 Project Structure

```
golang-capstone/
├── cmd/                    # Service entry points
│   ├── gateway/
│   ├── auth-service/
│   ├── team-service/
│   ├── asset-service/
│   └── worker-service/
├── internal/              # Internal packages (not importable)
│   ├── auth/
│   ├── team/
│   ├── asset/
│   ├── worker/
│   ├── gateway/
│   └── common/
├── pkg/                   # Public packages
│   ├── database/
│   ├── redis/
│   └── rabbitmq/
├── migrations/            # SQL migration files
│   ├── auth/
│   ├── team/
│   └── asset/
├── docs/                  # Documentation
├── docker-compose.yml     # Infrastructure services
├── Makefile              # Build and run commands
└── README.md
```

## 🔌 API Endpoints

### Auth Service (`/api/v1/auth`)
- `POST /register` - Register new user
- `POST /login` - Login and get JWT tokens
- `POST /logout` - Logout and invalidate token
- `POST /refresh` - Refresh access token
- `GET /users` - List all users
- `GET /users/:id` - Get user details

### Team Service (`/api/v1/teams`)
- `POST /teams` - Create team (managers only)
- `GET /teams` - List user's teams
- `GET /teams/:id` - Get team details
- `POST /teams/:id/managers` - Add manager
- `DELETE /teams/:id/managers/:userId` - Remove manager
- `POST /teams/:id/members` - Add member
- `DELETE /teams/:id/members/:userId` - Remove member

### Asset Service (`/api/v1/assets`)
- `POST /folders` - Create folder
- `GET /folders` - List folders
- `GET /folders/:id` - Get folder with notes
- `PUT /folders/:id` - Update folder
- `DELETE /folders/:id` - Delete folder
- `POST /notes` - Create note
- `GET /notes/:id` - Get note
- `PUT /notes/:id` - Update note
- `DELETE /notes/:id` - Delete note
- `POST /share` - Share folder/note
- `DELETE /share/:permissionId` - Revoke access
- `GET /shared-with-me` - List shared assets

### Worker Service (`/api/v1/import`)
- `POST /import-users` - Upload CSV to import users
- `GET /jobs/:jobId` - Check import job status

## 🧪 Testing

```bash
# Run all tests
make test

# Run tests with coverage
make test-coverage
```

## 🛠️ Development

### Running Individual Services

Each service can be run independently:

```bash
go run cmd/auth-service/main.go
go run cmd/team-service/main.go
go run cmd/asset-service/main.go
go run cmd/worker-service/main.go
go run cmd/gateway/main.go
```

### Database Migrations

Migrations are located in the `migrations/` directory, organized by service:

```bash
# Run specific service migrations
make migrate-auth-up
make migrate-team-up
make migrate-asset-up

# Run all migrations
make migrate-up
```

## 📊 Monitoring

- **RabbitMQ Management UI**: http://localhost:15672 (guest/guest)
- **Database Clients**: Connect to PostgreSQL on ports 5432, 5433, 5434

## 🔒 Security Features

- Password hashing with bcrypt (cost 12)
- JWT-based authentication
- Token blacklisting on logout
- Role-based access control (RBAC)
- Resource-based authorization
- Parameterized SQL queries (SQL injection protection)
- CORS configuration
- Rate limiting

## 📝 Stage Implementation Status

### ✅ Stage 1: Core Foundation
- [x] Auth & User Management Service
- [x] Team Management Service

### 🚧 Stage 2: Domain & Concurrency
- [ ] Asset Management & Sharing Service
- [ ] Bulk User Import with Concurrency

## 🤝 Contributing

This is a capstone project for the 2026 Golang Intern Course.

## 📄 License

MIT License
