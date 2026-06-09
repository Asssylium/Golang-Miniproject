# Copy .env.example to .env
if (-not (Test-Path .env)) {
    Copy-Item .env.example .env
    Write-Host "✓ Created .env file from .env.example"
} else {
    Write-Host "✓ .env file already exists"
}

# Start Docker services
Write-Host "`nStarting Docker infrastructure..."
docker-compose up -d

# Wait for services to be healthy
Write-Host "`nWaiting for services to be ready..."
Start-Sleep -Seconds 15

# Check if PostgreSQL is ready
$maxAttempts = 30
$attempt = 0
$ready = $false

while (-not $ready -and $attempt -lt $maxAttempts) {
    try {
        $env:PGPASSWORD = "postgres"
        $result = psql -h localhost -p 5432 -U postgres -d postgres -c "SELECT 1" 2>&1
        if ($LASTEXITCODE -eq 0) {
            $ready = $true
            Write-Host "✓ PostgreSQL is ready"
        }
    } catch {
        $attempt++
        Write-Host "Waiting for PostgreSQL... (attempt $attempt/$maxAttempts)"
        Start-Sleep -Seconds 2
    }
}

if (-not $ready) {
    Write-Host "⚠ PostgreSQL did not start in time. Please check Docker logs."
    exit 1
}

# Run migrations
Write-Host "`nRunning database migrations..."

# Auth DB migrations
Write-Host "Running Auth DB migrations..."
$env:PGPASSWORD = "postgres"
Get-ChildItem -Path "migrations\auth\*.sql" | ForEach-Object {
    Write-Host "  Applying $_..."
    psql -h localhost -p 5432 -U postgres -d users_db -f $_.FullName
}

# Team DB migrations
Write-Host "Running Team DB migrations..."
Get-ChildItem -Path "migrations\team\*.sql" | ForEach-Object {
    Write-Host "  Applying $_..."
    psql -h localhost -p 5433 -U postgres -d teams_db -f $_.FullName
}

# Asset DB migrations
Write-Host "Running Asset DB migrations..."
Get-ChildItem -Path "migrations\asset\*.sql" | ForEach-Object {
    Write-Host "  Applying $_..."
    psql -h localhost -p 5434 -U postgres -d assets_db -f $_.FullName
}

Write-Host "`n✓ Development environment setup complete!"
Write-Host "`nServices running:"
Write-Host "  - PostgreSQL (Auth): localhost:5432"
Write-Host "  - PostgreSQL (Team): localhost:5433"
Write-Host "  - PostgreSQL (Asset): localhost:5434"
Write-Host "  - Redis: localhost:6379"
Write-Host "  - RabbitMQ: localhost:5672"
Write-Host "  - RabbitMQ Management: http://localhost:15672 (guest/guest)"
Write-Host "`nNext steps:"
Write-Host "  1. Run services: make run-auth, make run-team, etc."
Write-Host "  2. Or use: go run cmd/auth-service/main.go"
