# Professional Authentication System in Go

A production-ready, enterprise-grade authentication system built with Go and PostgreSQL, implementing industry-standard security practices.

## 🚀 Features

### Core Authentication
- ✅ **User Registration** with email verification
- ✅ **Secure Login** with Argon2id password hashing
- ✅ **JWT Tokens** with RS256 asymmetric signing
- ✅ **Refresh Token Rotation** with replay attack detection
- ✅ **Logout** with token revocation
- ✅ **Password Reset** flow with time-limited tokens
- ✅ **Password Change** with session revocation

### Security Features
- ✅ **Brute Force Protection** with progressive delays
- ✅ **Account Lockout** after failed attempts
- ✅ **Rate Limiting** (IP-based and user-based)
- ✅ **Breached Password Detection** (Have I Been Pwned API)
- ✅ **Device Fingerprinting** from User-Agent
- ✅ **IP Tracking** and location monitoring
- ✅ **Audit Logging** for all authentication events
- ✅ **CSRF Protection** support
- ✅ **Security Headers** (HSTS, CSP, X-Frame-Options, etc.)

### Session Management
- ✅ **Multi-Device Sessions** with device information
- ✅ **Active Session Listing** with device details
- ✅ **Session Revocation** (single or all sessions)
- ✅ **Token Replay Detection** with automatic session termination

### Token System
- ✅ **Access Tokens** (JWT, 15-minute lifespan)
- ✅ **Refresh Tokens** (Opaque, 30-day lifespan with rotation)
- ✅ **JWKS Endpoint** for public key distribution
- ✅ **Key Rotation** support with `kid` header

### Database & Infrastructure
- ✅ **PostgreSQL** for persistent storage
- ✅ **Redis** for rate limiting and caching
- ✅ **Database Migrations** with up/down scripts
- ✅ **Connection Pooling** and health checks
- ✅ **RBAC** (Role-Based Access Control)

## 📋 Prerequisites

- Go 1.21 or higher
- PostgreSQL 15 or higher
- Redis 7 or higher
- Docker and Docker Compose (optional)

## 🛠️ Quick Start

### 1. Clone and Setup

```bash
cd "Professional Auth Sytem in Go"
cp .env.example .env
```

### 2. Configure Environment

Edit `.env` file with your settings:
```env
DB_PASSWORD=your_secure_password
SMTP_USERNAME=your_email@gmail.com
SMTP_PASSWORD=your_app_password
```

### 3. Generate RSA Keys

```bash
make keys
```

### 4. Start with Docker Compose

```bash
make docker-up
```

This will start:
- PostgreSQL on port 5436
- Redis on port 6380
- Application on port 8081
- Prometheus on port 9091

### 5. Run Migrations

```bash
# Set DATABASE_URL
export DATABASE_URL="postgresql://authuser:authpass123@localhost:5432/auth_system?sslmode=disable"

# Run migrations
make migrate-up
```

### 6. Start the Server

```bash
make run
```

## 📚 API Documentation

### Base URL
```
http://localhost:8081/api/v1
```

### Authentication Endpoints

#### Register
```http
POST /api/v1/auth/register
Content-Type: application/json

{
  "email": "user@example.com",
  "password": "SecurePass123!",
  "full_name": "John Doe"
}
```

#### Login
```http
POST /api/v1/auth/login
Content-Type: application/json

{
  "email": "user@example.com",
  "password": "SecurePass123!"
}
```

Response:
```json
{
  "access_token": "eyJhbGc...",
  "refresh_token": "random_token_here",
  "expires_in": 900,
  "token_type": "Bearer",
  "user": {
    "id": "uuid",
    "email": "user@example.com",
    "full_name": "John Doe",
    "is_email_verified": true
  }
}
```

#### Refresh Token
```http
POST /api/v1/auth/refresh
Content-Type: application/json

{
  "refresh_token": "your_refresh_token"
}
```

#### Logout
```http
POST /api/v1/auth/logout
Content-Type: application/json

{
  "refresh_token": "your_refresh_token"
}
```

#### Verify Email
```http
GET /api/v1/auth/verify-email?token=verification_token
```

### User Management Endpoints

#### Get Profile
```http
GET /api/v1/user/profile
Authorization: Bearer {access_token}
```

#### Update Profile
```http
PUT /api/v1/user/profile
Authorization: Bearer {access_token}
Content-Type: application/json

{
  "full_name": "Jane Doe"
}
```

#### Change Password
```http
POST /api/v1/user/password/change
Authorization: Bearer {access_token}
Content-Type: application/json

{
  "old_password": "OldPass123!",
  "new_password": "NewPass123!"
}
```

#### Request Password Reset
```http
POST /api/v1/user/password/reset
Content-Type: application/json

{
  "email": "user@example.com"
}
```

#### Confirm Password Reset
```http
POST /api/v1/user/password/reset/confirm
Content-Type: application/json

{
  "token": "reset_token",
  "new_password": "NewPass123!"
}
```

### Session Management Endpoints

#### List Active Sessions
```http
GET /api/v1/sessions
Authorization: Bearer {access_token}
```

#### Revoke Specific Session
```http
DELETE /api/v1/sessions/{session_id}
Authorization: Bearer {access_token}
```

#### Revoke All Sessions
```http
DELETE /api/v1/sessions
Authorization: Bearer {access_token}
```

### Utility Endpoints

#### Health Check
```http
GET /health
```

#### JWKS (Public Keys)
```http
GET /.well-known/jwks.json
```

## 🔐 Security Best Practices

### Password Requirements
- Minimum 8 characters
- At least one uppercase letter
- At least one lowercase letter
- At least one number
- At least one special character
- Not found in data breaches (HIBP check)

### Token Security
- Access tokens: 15-minute lifespan
- Refresh tokens: 30-day lifespan with rotation
- Tokens stored hashed in database
- Replay attack detection
- Automatic session revocation on suspicious activity

### Rate Limiting
- 60 requests per minute per IP (global)
- 10 requests per minute for auth endpoints
- Progressive delays on failed login attempts
- Account lockout after 5 failed attempts (15-minute duration)

## 🏗️ Architecture

### Database Schema
- `users` - User accounts
- `refresh_tokens` - Refresh token storage with device info
- `email_verification_tokens` - Email verification tokens
- `password_reset_tokens` - Password reset tokens
- `auth_events` - Audit log
- `roles` & `permissions` - RBAC system
- `user_roles` - User-role assignments

### Technology Stack
- **Language**: Go 1.21+
- **Web Framework**: Chi Router
- **Database**: PostgreSQL 15+
- **Cache/Rate Limiting**: Redis 7+
- **Password Hashing**: Argon2id
- **JWT Signing**: RS256 (RSA)
- **Containerization**: Docker & Docker Compose

## 🧪 Testing

### Run Tests
```bash
make test
```

### Test Coverage
```bash
make test-coverage
```

### Using Postman
Import the `postman_collection.json` file into Postman to test all endpoints.

## 📊 Monitoring

### Prometheus Metrics
Access metrics at: `http://localhost:9091`

Available metrics:
- Authentication success/failure rates
- Token refresh counts
- Failed login attempts
- Active sessions
- API response times

### Health Check
```bash
curl http://localhost:8081/health
```

## 🚢 Deployment

### Docker Production Build
```bash
docker build -t auth-system:latest .
docker run -p 8081:8080 --env-file .env auth-system:latest
```

### Environment Variables
See `.env.example` for all required environment variables.

### Database Migrations
```bash
# Up
psql $DATABASE_URL -f migrations/001_initial_schema.up.sql

# Down
psql $DATABASE_URL -f migrations/001_initial_schema.down.sql
```

## 📝 License

MIT License - feel free to use this in your projects!

## 🤝 Contributing

Contributions are welcome! Please feel free to submit a Pull Request.

## 📧 Support

For issues and questions, please open an issue on GitHub.

---

**Built with ❤️ using Go and PostgreSQL**
