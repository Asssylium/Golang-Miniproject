# Local Testing Setup Guide

This guide helps you run and test the microservices locally **without Docker**.

## Prerequisites

1. **Go 1.22+** - Install from https://go.dev/dl/
2. **PostgreSQL 16** - Install locally or use a cloud instance
3. **Redis** - Install locally or use a cloud instance
4. **RabbitMQ** (Optional for Worker Service) - Install locally or use a cloud instance

## Quick Start (Windows)

### Step 1: Install Dependencies

```powershell
# Install PostgreSQL (using Chocolatey)
choco install postgresql

# Install Redis (using Chocolatey)
choco install redis-64

# Or download portable versions:
# PostgreSQL Portable: https://get.enterprisedb.com/postgresql/postgresql-16.1-1-windows-x64-binaries.zip
# Redis for Windows: https://github.com/microsoftarchive/redis/releases
```

### Step 2: Setup Databases

```powershell
# Create databases using psql
psql -U postgres -c "CREATE DATABASE users_db;"
psql -U postgres -c "CREATE DATABASE teams_db;"
psql -U postgres -c "CREATE DATABASE assets_db;"

# Run migrations
$env:PGPASSWORD = "postgres"
Get-ChildItem migrations\auth\*.sql | ForEach-Object { psql -h localhost -p 5432 -U postgres -d users_db -f $_.FullName }
Get-ChildItem migrations\team\*.sql | ForEach-Object { psql -h localhost -p 5432 -U postgres -d teams_db -f $_.FullName }
Get-ChildItem migrations\asset\*.sql | ForEach-Object { psql -h localhost -p 5432 -U postgres -d assets_db -f $_.FullName }
```

### Step 3: Configure Environment

Create `.env` file in project root:

```env
# Database Configuration (all on same PostgreSQL instance)
AUTH_DB_HOST=localhost
AUTH_DB_PORT=5432
AUTH_DB_USER=postgres
AUTH_DB_PASSWORD=postgres
AUTH_DB_NAME=users_db

TEAM_DB_HOST=localhost
TEAM_DB_PORT=5432
TEAM_DB_USER=postgres
TEAM_DB_PASSWORD=postgres
TEAM_DB_NAME=teams_db

ASSET_DB_HOST=localhost
ASSET_DB_PORT=5432
ASSET_DB_USER=postgres
ASSET_DB_PASSWORD=postgres
ASSET_DB_NAME=assets_db

# Redis Configuration
REDIS_HOST=localhost
REDIS_PORT=6379
REDIS_PASSWORD=

# RabbitMQ Configuration (optional for worker service)
RABBITMQ_HOST=localhost
RABBITMQ_PORT=5672
RABBITMQ_USER=guest
RABBITMQ_PASSWORD=guest

# JWT Configuration
JWT_SECRET=my-super-secret-key-change-in-production-12345
JWT_ACCESS_TOKEN_EXPIRY=15m
JWT_REFRESH_TOKEN_EXPIRY=168h

# Service Ports
GATEWAY_PORT=8080
AUTH_SERVICE_PORT=8081
TEAM_SERVICE_PORT=8082
ASSET_SERVICE_PORT=8083
WORKER_SERVICE_PORT=8084

# Service URLs (for inter-service communication)
AUTH_SERVICE_URL=http://localhost:8081
TEAM_SERVICE_URL=http://localhost:8082
ASSET_SERVICE_URL=http://localhost:8083
WORKER_SERVICE_URL=http://localhost:8084
```

### Step 4: Install Go Dependencies

```powershell
go mod tidy
```

### Step 5: Run Services

**Open 5 separate PowerShell terminals and run:**

```powershell
# Terminal 1: Auth Service
go run cmd/auth-service/main.go

# Terminal 2: Team Service
go run cmd/team-service/main.go

# Terminal 3: Asset Service
go run cmd/asset-service/main.go

# Terminal 4: Worker Service
go run cmd/worker-service/main.go

# Terminal 5: API Gateway
go run cmd/gateway/main.go
```

**Or use the Makefile (if you have Make installed):**

```powershell
# In separate terminals
make run-auth
make run-team
make run-asset
make run-worker
make run-gateway
```

### Step 6: Test the API

```powershell
# 1. Register a manager
curl -X POST http://localhost:8080/api/v1/auth/register `
  -H "Content-Type: application/json" `
  -d '{
    "username": "john_manager",
    "email": "john@example.com",
    "password": "password123",
    "role": "manager"
  }'

# 2. Register a member
curl -X POST http://localhost:8080/api/v1/auth/register `
  -H "Content-Type: application/json" `
  -d '{
    "username": "jane_member",
    "email": "jane@example.com",
    "password": "password123",
    "role": "member"
  }'

# 3. Login as manager
curl -X POST http://localhost:8080/api/v1/auth/login `
  -H "Content-Type: application/json" `
  -d '{
    "email": "john@example.com",
    "password": "password123"
  }'

# Save the access_token from response

# 4. Create a team (use token from login)
$token = "YOUR_ACCESS_TOKEN_HERE"
curl -X POST http://localhost:8080/api/v1/teams `
  -H "Content-Type: application/json" `
  -H "Authorization: Bearer $token" `
  -d '{
    "team_name": "Engineering Team"
  }'

# 5. Create a folder
curl -X POST http://localhost:8080/api/v1/assets/folders `
  -H "Content-Type: application/json" `
  -H "Authorization: Bearer $token" `
  -d '{
    "folder_name": "My Projects"
  }'

# 6. Create a note (use folder_id from previous response)
curl -X POST http://localhost:8080/api/v1/assets/notes `
  -H "Content-Type: application/json" `
  -H "Authorization: Bearer $token" `
  -d '{
    "note_name": "Meeting Notes",
    "content": "Team meeting scheduled for next Monday",
    "folder_id": "FOLDER_ID_HERE"
  }'

# 7. Share a folder
curl -X POST http://localhost:8080/api/v1/assets/share `
  -H "Content-Type: application/json" `
  -H "Authorization: Bearer $token" `
  -d '{
    "resource_type": "folder",
    "resource_id": "FOLDER_ID_HERE",
    "grant_to_user_id": "JANE_USER_ID_HERE",
    "permission_level": "read"
  }'

# 8. Test bulk import (create test CSV first)
# Create test-users.csv:
# username,email,password,role
# user1,user1@example.com,pass123,member
# user2,user2@example.com,pass123,manager

curl -X POST http://localhost:8080/api/v1/import-users `
  -H "Authorization: Bearer $token" `
  -F "file=@test-users.csv"

# Check import job status
curl -X GET http://localhost:8080/api/v1/jobs/JOB_ID_HERE `
  -H "Authorization: Bearer $token"
```

## Testing with Postman

1. Import the API collection (create one from the endpoints above)
2. Set environment variables:
   - `base_url`: http://localhost:8080/api/v1
   - `access_token`: (will be set after login)

## Troubleshooting

### PostgreSQL Connection Issues

```powershell
# Check if PostgreSQL is running
Get-Service -Name postgresql*

# Start PostgreSQL service
Start-Service postgresql-x64-16
```

### Redis Connection Issues

```powershell
# Check if Redis is running
Get-Service redis

# Start Redis (if installed as Windows service)
Start-Service redis

# Or run Redis manually
redis-server
```

### Port Already in Use

```powershell
# Find process using port
netstat -ano | findstr :8080

# Kill process
taskkill /PID <PID> /F
```

### Database Migration Issues

```powershell
# Drop and recreate databases
psql -U postgres -c "DROP DATABASE IF EXISTS users_db;"
psql -U postgres -c "CREATE DATABASE users_db;"

# Re-run migrations
$env:PGPASSWORD = "postgres"
Get-ChildItem migrations\auth\*.sql | ForEach-Object { psql -h localhost -p 5432 -U postgres -d users_db -f $_.FullName }
```

## Architecture Overview

```
┌─────────────────────┐
│   API Gateway       │  Port 8080
│   (JWT Validation)  │
└──────────┬──────────┘
           │
    ┌──────┼──────────────────┬────────────┐
    │      │                  │            │
┌───▼──┐ ┌─▼───┐ ┌───────▼───┐  ┌───────▼───┐
│ Auth │ │Team │ │   Asset   │  │  Worker   │
│ 8081 │ │8082 │ │   8083    │  │   8084    │
└──┬───┘ └──┬──┘ └─────┬─────┘  └─────┬─────┘
   │        │          │              │
   │        │          │              │
┌──▼────────▼──────────▼──────────────▼────┐
│  PostgreSQL (3 DBs) + Redis + RabbitMQ   │
└───────────────────────────────────────────┘
```

## API Endpoints Summary

### Auth Service
- POST `/api/v1/auth/register` - Register user
- POST `/api/v1/auth/login` - Login
- POST `/api/v1/auth/logout` - Logout
- POST `/api/v1/auth/refresh` - Refresh token
- GET `/api/v1/auth/users` - List users
- GET `/api/v1/auth/users/:id` - Get user

### Team Service
- POST `/api/v1/teams` - Create team
- GET `/api/v1/teams` - List user teams
- GET `/api/v1/teams/:id` - Get team
- POST `/api/v1/teams/:id/managers` - Add manager
- DELETE `/api/v1/teams/:id/managers/:userId` - Remove manager
- POST `/api/v1/teams/:id/members` - Add member
- DELETE `/api/v1/teams/:id/members/:userId` - Remove member

### Asset Service
- POST `/api/v1/assets/folders` - Create folder
- GET `/api/v1/assets/folders` - List folders
- GET `/api/v1/assets/folders/:id` - Get folder with notes
- PUT `/api/v1/assets/folders/:id` - Update folder
- DELETE `/api/v1/assets/folders/:id` - Delete folder
- POST `/api/v1/assets/notes` - Create note
- GET `/api/v1/assets/notes/:id` - Get note
- PUT `/api/v1/assets/notes/:id` - Update note
- DELETE `/api/v1/assets/notes/:id` - Delete note
- POST `/api/v1/assets/share` - Share resource
- DELETE `/api/v1/assets/share/:permissionId` - Revoke access
- GET `/api/v1/assets/shared-with-me` - Get shared resources

### Worker Service
- POST `/api/v1/import-users` - Bulk import users (CSV)
- GET `/api/v1/jobs/:jobId` - Get job status

## Next Steps

1. Run all services
2. Test endpoints with curl or Postman
3. Check logs for any errors
4. Verify data in PostgreSQL databases
5. Test concurrent CSV import with Worker Service

## Production Considerations

For production deployment, consider:
- Use managed PostgreSQL (AWS RDS, Azure Database, etc.)
- Use managed Redis (ElastiCache, Azure Cache)
- Deploy services as containers (Docker/Kubernetes)
- Add proper logging and monitoring
- Use environment-specific configurations
- Enable HTTPS/TLS
- Add rate limiting and API throttling
- Implement proper secret management
