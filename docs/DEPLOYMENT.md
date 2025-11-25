# Deployment Guide

## Prerequisites

- Docker and Docker Compose
- PostgreSQL 15+ (if not using Docker)
- Redis 7+ (if not using Docker)
- Domain name with SSL certificate (for production)

## Environment Setup

### 1. Clone Repository

```bash
cd "Professional Auth Sytem in Go"
```

### 2. Configure Environment

```bash
cp .env.example .env
```

Edit `.env` with production values:

```env
# Server
SERVER_PORT=8080
SERVER_HOST=0.0.0.0
ENVIRONMENT=production

# Database (use strong password!)
DB_PASSWORD=your_very_secure_password_here

# Email (use app-specific password)
SMTP_USERNAME=your-email@gmail.com
SMTP_PASSWORD=your-app-password

# Frontend URLs
FRONTEND_URL=https://yourapp.com
EMAIL_VERIFICATION_URL=https://yourapp.com/verify-email
PASSWORD_RESET_URL=https://yourapp.com/reset-password

# Security
ENABLE_HIBP_CHECK=true
```

### 3. Generate RSA Keys

```bash
make keys
```

This creates:
- `keys/private.pem` - Private key for signing JWTs
- `keys/public.pem` - Public key for verifying JWTs

**Important**: Keep `private.pem` secure! Never commit to version control.

## Deployment Options

### Option 1: Docker Compose (Recommended)

#### Start Services

```bash
docker-compose up -d
```

This starts:
- PostgreSQL database
- Redis cache
- Application server
- Prometheus monitoring

#### Run Migrations

```bash
# Connect to database
docker-compose exec postgres psql -U authuser -d auth_system

# Or use psql directly
export DATABASE_URL="postgresql://authuser:authpass123@localhost:5432/auth_system?sslmode=disable"
make migrate-up
```

#### View Logs

```bash
docker-compose logs -f app
```

#### Stop Services

```bash
docker-compose down
```

### Option 2: Manual Deployment

#### Install Dependencies

```bash
go mod download
```

#### Setup PostgreSQL

```bash
# Create database
createdb auth_system

# Run migrations
export DATABASE_URL="postgresql://user:pass@localhost:5432/auth_system?sslmode=disable"
psql $DATABASE_URL -f migrations/001_initial_schema.up.sql
```

#### Setup Redis

```bash
# Install Redis
brew install redis  # macOS
sudo apt install redis-server  # Ubuntu

# Start Redis
redis-server
```

#### Build Application

```bash
make build
```

#### Run Application

```bash
./bin/server
```

### Option 3: Cloud Deployment

#### AWS Deployment

1. **Database**: Use RDS PostgreSQL
2. **Cache**: Use ElastiCache Redis
3. **Application**: Deploy to ECS, EKS, or EC2
4. **Secrets**: Use AWS Secrets Manager
5. **Load Balancer**: Use ALB with SSL certificate

#### Google Cloud Deployment

1. **Database**: Use Cloud SQL PostgreSQL
2. **Cache**: Use Memorystore Redis
3. **Application**: Deploy to Cloud Run or GKE
4. **Secrets**: Use Secret Manager
5. **Load Balancer**: Use Cloud Load Balancing

#### Heroku Deployment

```bash
# Install Heroku CLI
brew install heroku/brew/heroku

# Login
heroku login

# Create app
heroku create your-app-name

# Add PostgreSQL
heroku addons:create heroku-postgresql:hobby-dev

# Add Redis
heroku addons:create heroku-redis:hobby-dev

# Set environment variables
heroku config:set ENVIRONMENT=production
heroku config:set JWT_PRIVATE_KEY_PATH=./keys/private.pem
# ... set all other env vars

# Deploy
git push heroku main

# Run migrations
heroku run psql $DATABASE_URL -f migrations/001_initial_schema.up.sql
```

## Production Checklist

### Security

- [ ] HTTPS enabled with valid SSL certificate
- [ ] Environment variables secured (not in code)
- [ ] RSA keys generated and secured
- [ ] Database password is strong and unique
- [ ] SMTP credentials configured
- [ ] CORS configured for production domain
- [ ] Rate limiting enabled
- [ ] Security headers configured

### Database

- [ ] PostgreSQL 15+ installed
- [ ] Database migrations run
- [ ] Connection pooling configured
- [ ] Backups configured
- [ ] SSL/TLS enabled for database connections

### Monitoring

- [ ] Prometheus metrics enabled
- [ ] Health check endpoint accessible
- [ ] Logging configured
- [ ] Error tracking setup (Sentry, etc.)
- [ ] Uptime monitoring (Pingdom, etc.)

### Performance

- [ ] Redis cache configured
- [ ] Connection pools optimized
- [ ] Rate limiting configured
- [ ] CDN configured (if applicable)

## SSL/TLS Setup

### Using Let's Encrypt

```bash
# Install certbot
sudo apt install certbot

# Get certificate
sudo certbot certonly --standalone -d yourdomain.com

# Certificates will be in:
# /etc/letsencrypt/live/yourdomain.com/fullchain.pem
# /etc/letsencrypt/live/yourdomain.com/privkey.pem
```

### Nginx Reverse Proxy

```nginx
server {
    listen 80;
    server_name yourdomain.com;
    return 301 https://$server_name$request_uri;
}

server {
    listen 443 ssl http2;
    server_name yourdomain.com;

    ssl_certificate /etc/letsencrypt/live/yourdomain.com/fullchain.pem;
    ssl_certificate_key /etc/letsencrypt/live/yourdomain.com/privkey.pem;

    ssl_protocols TLSv1.2 TLSv1.3;
    ssl_ciphers HIGH:!aNULL:!MD5;

    location / {
        proxy_pass http://localhost:8080;
        proxy_set_header Host $host;
        proxy_set_header X-Real-IP $remote_addr;
        proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
        proxy_set_header X-Forwarded-Proto $scheme;
    }
}
```

## Database Backups

### Automated Backups

```bash
#!/bin/bash
# backup.sh

BACKUP_DIR="/backups"
DATE=$(date +%Y%m%d_%H%M%S)
DB_NAME="auth_system"
DB_USER="authuser"

# Create backup
pg_dump -U $DB_USER $DB_NAME | gzip > $BACKUP_DIR/backup_$DATE.sql.gz

# Keep only last 30 days
find $BACKUP_DIR -name "backup_*.sql.gz" -mtime +30 -delete
```

### Cron Job

```bash
# Run daily at 2 AM
0 2 * * * /path/to/backup.sh
```

## Monitoring Setup

### Prometheus

```yaml
# prometheus.yml
global:
  scrape_interval: 15s

scrape_configs:
  - job_name: 'auth-system'
    static_configs:
      - targets: ['localhost:8080']
    metrics_path: '/metrics'
```

### Grafana Dashboard

1. Install Grafana
2. Add Prometheus data source
3. Import dashboard for Go applications
4. Monitor:
   - Request rates
   - Error rates
   - Response times
   - Active sessions
   - Failed login attempts

## Scaling

### Horizontal Scaling

The application is stateless and can be scaled horizontally:

```yaml
# docker-compose.scale.yml
services:
  app:
    deploy:
      replicas: 3
```

### Load Balancing

Use Nginx or cloud load balancer:

```nginx
upstream auth_backend {
    server app1:8080;
    server app2:8080;
    server app3:8080;
}

server {
    location / {
        proxy_pass http://auth_backend;
    }
}
```

## Troubleshooting

### Application Won't Start

```bash
# Check logs
docker-compose logs app

# Common issues:
# - Database not ready: Wait for PostgreSQL to start
# - Missing keys: Run `make keys`
# - Wrong env vars: Check .env file
```

### Database Connection Issues

```bash
# Test connection
psql $DATABASE_URL

# Check PostgreSQL logs
docker-compose logs postgres
```

### Redis Connection Issues

```bash
# Test Redis
redis-cli ping

# Check Redis logs
docker-compose logs redis
```

### High Memory Usage

- Increase database connection pool limits
- Enable Redis maxmemory policy
- Monitor with Prometheus

## Maintenance

### Update Dependencies

```bash
go get -u ./...
go mod tidy
```

### Rotate RSA Keys

1. Generate new keys with different `kid`
2. Update JWKS endpoint to include both keys
3. Deploy new version
4. Remove old key after all tokens expire (15 minutes)

### Database Migrations

```bash
# Create new migration
touch migrations/002_new_feature.up.sql
touch migrations/002_new_feature.down.sql

# Run migration
psql $DATABASE_URL -f migrations/002_new_feature.up.sql
```

## Support

For deployment issues:
1. Check logs
2. Verify environment variables
3. Test database/Redis connections
4. Review security settings
5. Open GitHub issue if needed
