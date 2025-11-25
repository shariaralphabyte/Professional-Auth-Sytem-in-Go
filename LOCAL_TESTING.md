# Local Testing Guide - Docker Desktop

## Step 1: Verify Docker Desktop is Running

Make sure Docker Desktop is running on your Mac. You should see the Docker icon in your menu bar.

## Step 2: Navigate to Project Directory

```bash
cd "/Users/360infotech/Desktop/Professional Auth Sytem in Go"
```

## Step 3: Generate RSA Keys

```bash
mkdir -p keys
openssl genrsa -out keys/private.pem 4096
openssl rsa -in keys/private.pem -pubout -out keys/public.pem
```

You should see:
```
Generating RSA private key, 4096 bit long modulus
...
writing RSA key
```

## Step 4: Start Docker Services

```bash
docker-compose up -d
```

This will start:
- ✅ PostgreSQL (port 5432)
- ✅ Redis (port 6379)
- ✅ Auth API (port 8080)
- ✅ Prometheus (port 9090)

Wait about 10-15 seconds for all services to start.

## Step 5: Check Services are Running

```bash
docker-compose ps
```

You should see all services with status "Up":
```
NAME                  STATUS
auth_postgres         Up
auth_redis            Up
auth_app              Up
auth_prometheus       Up
```

## Step 6: View Application Logs

```bash
docker-compose logs -f app
```

You should see:
```
✓ Connected to PostgreSQL
✓ Connected to Redis
✓ Initialized password hasher
✓ Initialized JWT manager
✓ Initialized security components
✓ Initialized services
✓ Initialized handlers
✓ Initialized middleware
✓ Router configured
🚀 Server starting on 0.0.0.0:8080
```

Press `Ctrl+C` to stop viewing logs.

## Step 7: Run Database Migrations

```bash
docker-compose exec postgres psql -U authuser -d auth_system -f /docker-entrypoint-initdb.d/001_initial_schema.up.sql
```

Or manually:
```bash
export DATABASE_URL="postgresql://authuser:authpass123@localhost:5432/auth_system?sslmode=disable"
psql $DATABASE_URL -f migrations/001_initial_schema.up.sql
```

You should see:
```
CREATE EXTENSION
CREATE TABLE
CREATE TABLE
...
INSERT 0 3
INSERT 0 6
```

## Step 8: Test API is Working

```bash
curl http://localhost:8080/health
```

Expected response:
```json
{
  "status": "healthy",
  "checks": {
    "database": "ok",
    "redis": "ok"
  }
}
```

## Step 9: Test JWKS Endpoint

```bash
curl http://localhost:8080/.well-known/jwks.json
```

Expected response:
```json
{
  "keys": [
    {
      "kid": "default-key-1",
      "kty": "RSA",
      "alg": "RS256",
      "use": "sig",
      "n": "...",
      "e": "..."
    }
  ]
}
```

## Step 10: Test Registration (Quick Test)

```bash
curl -X POST http://localhost:8080/api/v1/auth/register \
  -H "Content-Type: application/json" \
  -d '{
    "email": "test@example.com",
    "password": "SecurePass123!",
    "full_name": "Test User"
  }'
```

Expected response:
```json
{
  "message": "Registration successful. Please verify your email.",
  "user": {
    "id": "...",
    "email": "test@example.com",
    "full_name": "Test User",
    "is_email_verified": false,
    "created_at": "..."
  },
  "verification_token": "..."
}
```

## ✅ System is Ready!

Now you can proceed to Postman testing.

---

## Troubleshooting

### Issue: Port Already in Use

If you see "port is already allocated":

```bash
# Stop any existing containers
docker-compose down

# Check what's using the port
lsof -i :8080
lsof -i :5432

# Kill the process or change ports in docker-compose.yml
```

### Issue: Database Connection Failed

```bash
# Check PostgreSQL logs
docker-compose logs postgres

# Restart PostgreSQL
docker-compose restart postgres

# Wait 10 seconds and try again
```

### Issue: Redis Connection Failed

```bash
# Check Redis logs
docker-compose logs redis

# Restart Redis
docker-compose restart redis
```

### Issue: Application Won't Start

```bash
# Check application logs
docker-compose logs app

# Common fixes:
# 1. Make sure keys are generated
ls -la keys/

# 2. Rebuild the application
docker-compose down
docker-compose up -d --build

# 3. Check .env file exists
ls -la .env
```

### Issue: Migrations Failed

```bash
# Check if database exists
docker-compose exec postgres psql -U authuser -l

# Recreate database
docker-compose exec postgres psql -U authuser -c "DROP DATABASE IF EXISTS auth_system;"
docker-compose exec postgres psql -U authuser -c "CREATE DATABASE auth_system;"

# Run migrations again
docker-compose exec postgres psql -U authuser -d auth_system -f /docker-entrypoint-initdb.d/001_initial_schema.up.sql
```

---

## Useful Commands

### View All Logs
```bash
docker-compose logs -f
```

### View Specific Service Logs
```bash
docker-compose logs -f app
docker-compose logs -f postgres
docker-compose logs -f redis
```

### Restart Services
```bash
docker-compose restart
```

### Stop Services
```bash
docker-compose down
```

### Stop and Remove All Data
```bash
docker-compose down -v
```

### Access PostgreSQL
```bash
docker-compose exec postgres psql -U authuser -d auth_system
```

### Access Redis CLI
```bash
docker-compose exec redis redis-cli
```

### Check Database Tables
```bash
docker-compose exec postgres psql -U authuser -d auth_system -c "\dt"
```

---

## Next Step: Postman Testing

Once all the above steps are successful, proceed to:
1. Open Postman
2. Import `postman_collection.json`
3. Follow the testing guide in the next section
