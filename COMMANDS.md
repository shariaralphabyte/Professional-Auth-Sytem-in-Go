# Command Reference - Quick Guide

## 🚀 One-Command Setup (Easiest)

```bash
./setup.sh
```

This automatically:
- ✅ Checks Docker is running
- ✅ Generates RSA keys
- ✅ Creates .env file
- ✅ Starts all services
- ✅ Runs database migrations
- ✅ Tests API health

---

## 📋 Manual Setup (Step by Step)

### 1. Generate Keys
```bash
mkdir -p keys
openssl genrsa -out keys/private.pem 4096
openssl rsa -in keys/private.pem -pubout -out keys/public.pem
```

### 2. Start Services
```bash
docker-compose up -d
```

### 3. Run Migrations
```bash
docker-compose exec postgres psql -U authuser -d auth_system -f /docker-entrypoint-initdb.d/001_initial_schema.up.sql
```

### 4. Test API
```bash
curl http://localhost:8080/health
```

---

## 🔍 Monitoring Commands

### View All Logs
```bash
docker-compose logs -f
```

### View API Logs Only
```bash
docker-compose logs -f app
```

### Check Service Status
```bash
docker-compose ps
```

### Check Health
```bash
curl http://localhost:8080/health
```

---

## 🧪 Quick API Tests

### Register User
```bash
curl -X POST http://localhost:8080/api/v1/auth/register \
  -H "Content-Type: application/json" \
  -d '{
    "email": "test@example.com",
    "password": "SecurePass123!",
    "full_name": "Test User"
  }'
```

### Login
```bash
curl -X POST http://localhost:8080/api/v1/auth/login \
  -H "Content-Type: application/json" \
  -d '{
    "email": "test@example.com",
    "password": "SecurePass123!"
  }'
```

### Get JWKS
```bash
curl http://localhost:8080/.well-known/jwks.json
```

---

## 🗄️ Database Commands

### Access PostgreSQL
```bash
docker-compose exec postgres psql -U authuser -d auth_system
```

### List Tables
```bash
docker-compose exec postgres psql -U authuser -d auth_system -c "\dt"
```

### View Users
```bash
docker-compose exec postgres psql -U authuser -d auth_system -c "SELECT id, email, full_name, is_email_verified FROM users;"
```

### View Auth Events
```bash
docker-compose exec postgres psql -U authuser -d auth_system -c "SELECT event_type, event_status, created_at FROM auth_events ORDER BY created_at DESC LIMIT 10;"
```

---

## 🔴 Redis Commands

### Access Redis CLI
```bash
docker-compose exec redis redis-cli
```

### Check Rate Limits
```bash
docker-compose exec redis redis-cli KEYS "rate_limit:*"
```

### Check Failed Attempts
```bash
docker-compose exec redis redis-cli KEYS "failed_attempts:*"
```

---

## 🛑 Stop/Restart Commands

### Stop All Services
```bash
docker-compose down
```

### Stop and Remove Data
```bash
docker-compose down -v
```

### Restart All Services
```bash
docker-compose restart
```

### Restart API Only
```bash
docker-compose restart app
```

### Rebuild and Restart
```bash
docker-compose down
docker-compose up -d --build
```

---

## 🔧 Troubleshooting Commands

### Check Docker Status
```bash
docker ps
```

### Check Port Usage
```bash
lsof -i :8080
lsof -i :5432
lsof -i :6379
```

### View Disk Usage
```bash
docker system df
```

### Clean Up Docker
```bash
docker system prune -a
```

### Reset Everything
```bash
docker-compose down -v
rm -rf keys/
./setup.sh
```

---

## 📊 Access Points

| Service | URL |
|---------|-----|
| API | http://localhost:8080 |
| Health Check | http://localhost:8080/health |
| JWKS | http://localhost:8080/.well-known/jwks.json |
| Prometheus | http://localhost:9090 |
| PostgreSQL | localhost:5432 |
| Redis | localhost:6379 |

---

## 📚 Documentation Files

| File | Purpose |
|------|---------|
| `README.md` | Main documentation |
| `QUICKSTART.md` | 5-minute setup |
| `LOCAL_TESTING.md` | Docker setup guide |
| `POSTMAN_TESTING.md` | Postman testing guide |
| `docs/API.md` | API reference |
| `docs/SECURITY.md` | Security guide |
| `docs/DEPLOYMENT.md` | Production deployment |

---

## 🎯 Common Workflows

### Fresh Start
```bash
docker-compose down -v
./setup.sh
```

### View Logs While Testing
```bash
# Terminal 1
docker-compose logs -f app

# Terminal 2
# Use Postman or curl commands
```

### Check Database After Testing
```bash
docker-compose exec postgres psql -U authuser -d auth_system
\dt
SELECT * FROM users;
SELECT * FROM auth_events ORDER BY created_at DESC LIMIT 5;
\q
```

### Monitor Redis Activity
```bash
docker-compose exec redis redis-cli MONITOR
```

---

## ⚡ Quick Reference

```bash
# Start everything
./setup.sh

# View logs
docker-compose logs -f app

# Test API
curl http://localhost:8080/health

# Stop everything
docker-compose down

# Reset everything
docker-compose down -v && ./setup.sh
```
