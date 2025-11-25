# Quick Start Guide

## 🚀 Get Started in 5 Minutes

### Step 1: Prerequisites

Make sure you have installed:
- Docker and Docker Compose
- Make (optional, for convenience)

### Step 2: Clone and Configure

```bash
cd "Professional Auth Sytem in Go"
cp .env.example .env
```

### Step 3: Generate Keys

```bash
make keys
```

Or manually:
```bash
mkdir -p keys
openssl genrsa -out keys/private.pem 4096
openssl rsa -in keys/private.pem -pubout -out keys/public.pem
```

### Step 4: Start Services

```bash
make docker-up
```

This starts:
- ✅ PostgreSQL on port 5432
- ✅ Redis on port 6379
- ✅ Auth API on port 8080
- ✅ Prometheus on port 9090

### Step 5: Run Migrations

```bash
export DATABASE_URL="postgresql://authuser:authpass123@localhost:5432/auth_system?sslmode=disable"
make migrate-up
```

### Step 6: Test the API

```bash
# Health check
curl http://localhost:8080/health

# Register a user
curl -X POST http://localhost:8080/api/v1/auth/register \
  -H "Content-Type: application/json" \
  -d '{
    "email": "test@example.com",
    "password": "SecurePass123!",
    "full_name": "Test User"
  }'
```

## 📚 Next Steps

1. **Import Postman Collection**: Import `postman_collection.json` to test all endpoints
2. **Read API Docs**: Check `docs/API.md` for complete API reference
3. **Configure Email**: Set up SMTP in `.env` for email verification
4. **Review Security**: Read `docs/SECURITY.md` for security best practices

## 🔑 Default Credentials

**Database:**
- Host: localhost:5432
- User: authuser
- Password: authpass123
- Database: auth_system

**Redis:**
- Host: localhost:6379
- No password (development only)

## 📊 Access Points

- **API**: http://localhost:8080/api/v1
- **Health**: http://localhost:8080/health
- **JWKS**: http://localhost:8080/.well-known/jwks.json
- **Prometheus**: http://localhost:9090

## 🛑 Stop Services

```bash
make docker-down
```

## 💡 Tips

- Use Postman collection for easy testing
- Check logs: `docker-compose logs -f app`
- Database GUI: Use pgAdmin or DBeaver
- Redis GUI: Use RedisInsight

## ⚠️ Production Deployment

For production, see `docs/DEPLOYMENT.md` for:
- SSL/TLS setup
- Environment configuration
- Cloud deployment options
- Security hardening
