# API Documentation

## Overview

The Professional Auth System provides a RESTful API for user authentication and management. All endpoints return JSON responses.

## Base URL

```
http://localhost:8080/api/v1
```

## Authentication

Most endpoints require authentication using a JWT access token in the Authorization header:

```
Authorization: Bearer {access_token}
```

## Response Format

### Success Response
```json
{
  "data": {},
  "message": "Success message"
}
```

### Error Response
```json
{
  "error": "Error message",
  "details": "Additional error details"
}
```

## Rate Limiting

- **Global**: 60 requests per minute per IP
- **Auth Endpoints**: 10 requests per minute per IP
- **Failed Login**: Progressive delays after failed attempts
- **Account Lockout**: After 5 failed attempts (15-minute lockout)

## Endpoints

### Authentication

#### POST /auth/register
Register a new user account.

**Request:**
```json
{
  "email": "user@example.com",
  "password": "SecurePass123!",
  "full_name": "John Doe"
}
```

**Response (201):**
```json
{
  "message": "Registration successful. Please verify your email.",
  "user": {
    "id": "uuid",
    "email": "user@example.com",
    "full_name": "John Doe",
    "is_email_verified": false,
    "created_at": "2024-01-01T00:00:00Z"
  }
}
```

#### POST /auth/login
Login with email and password.

**Request:**
```json
{
  "email": "user@example.com",
  "password": "SecurePass123!"
}
```

**Response (200):**
```json
{
  "access_token": "eyJhbGciOiJSUzI1NiIs...",
  "refresh_token": "random_secure_token",
  "expires_in": 900,
  "token_type": "Bearer",
  "user": {
    "id": "uuid",
    "email": "user@example.com",
    "full_name": "John Doe"
  }
}
```

#### POST /auth/refresh
Refresh access token using refresh token.

**Request:**
```json
{
  "refresh_token": "your_refresh_token"
}
```

**Response (200):**
```json
{
  "access_token": "new_access_token",
  "refresh_token": "new_refresh_token",
  "expires_in": 900,
  "token_type": "Bearer"
}
```

#### POST /auth/logout
Logout and revoke refresh token.

**Request:**
```json
{
  "refresh_token": "your_refresh_token"
}
```

**Response (200):**
```json
{
  "message": "Logged out successfully"
}
```

#### GET /auth/verify-email
Verify email address with token.

**Query Parameters:**
- `token` (required): Email verification token

**Response (200):**
```json
{
  "message": "Email verified successfully"
}
```

### User Management

#### GET /user/profile
Get current user profile. Requires authentication.

**Headers:**
```
Authorization: Bearer {access_token}
```

**Response (200):**
```json
{
  "id": "uuid",
  "email": "user@example.com",
  "full_name": "John Doe",
  "is_email_verified": true,
  "is_active": true,
  "last_login_at": "2024-01-01T00:00:00Z",
  "created_at": "2024-01-01T00:00:00Z"
}
```

#### PUT /user/profile
Update user profile. Requires authentication.

**Headers:**
```
Authorization: Bearer {access_token}
```

**Request:**
```json
{
  "full_name": "Jane Doe"
}
```

**Response (200):**
```json
{
  "message": "Profile updated successfully"
}
```

#### POST /user/password/change
Change password. Requires authentication.

**Headers:**
```
Authorization: Bearer {access_token}
```

**Request:**
```json
{
  "old_password": "OldPass123!",
  "new_password": "NewPass123!"
}
```

**Response (200):**
```json
{
  "message": "Password changed successfully. Please login again."
}
```

#### POST /user/password/reset
Request password reset email.

**Request:**
```json
{
  "email": "user@example.com"
}
```

**Response (200):**
```json
{
  "message": "If the email exists, a password reset link has been sent"
}
```

#### POST /user/password/reset/confirm
Confirm password reset with token.

**Request:**
```json
{
  "token": "reset_token",
  "new_password": "NewPass123!"
}
```

**Response (200):**
```json
{
  "message": "Password reset successfully. Please login with your new password."
}
```

### Session Management

#### GET /sessions
List all active sessions. Requires authentication.

**Headers:**
```
Authorization: Bearer {access_token}
```

**Response (200):**
```json
{
  "sessions": [
    {
      "id": "session_uuid",
      "device_name": "Chrome on macOS",
      "device_type": "desktop",
      "browser": "Chrome 120",
      "os": "macOS",
      "ip_address": "192.168.1.1",
      "last_used_at": "2024-01-01 12:00:00",
      "created_at": "2024-01-01 10:00:00",
      "is_current": true
    }
  ]
}
```

#### DELETE /sessions/{id}
Revoke a specific session. Requires authentication.

**Headers:**
```
Authorization: Bearer {access_token}
```

**Response (200):**
```json
{
  "message": "Session revoked successfully"
}
```

#### DELETE /sessions
Revoke all sessions. Requires authentication.

**Headers:**
```
Authorization: Bearer {access_token}
```

**Response (200):**
```json
{
  "message": "All sessions revoked successfully"
}
```

### Utility Endpoints

#### GET /health
Health check endpoint.

**Response (200):**
```json
{
  "status": "healthy",
  "checks": {
    "database": "ok",
    "redis": "ok"
  }
}
```

#### GET /.well-known/jwks.json
Get JSON Web Key Set for token validation.

**Response (200):**
```json
{
  "keys": [
    {
      "kid": "default-key-1",
      "kty": "RSA",
      "alg": "RS256",
      "use": "sig",
      "n": "base64_encoded_modulus",
      "e": "base64_encoded_exponent"
    }
  ]
}
```

## Error Codes

| Code | Description |
|------|-------------|
| 200 | Success |
| 201 | Created |
| 400 | Bad Request |
| 401 | Unauthorized |
| 403 | Forbidden |
| 404 | Not Found |
| 429 | Too Many Requests |
| 500 | Internal Server Error |
| 503 | Service Unavailable |

## Security Headers

All responses include security headers:
- `X-Content-Type-Options: nosniff`
- `X-Frame-Options: DENY`
- `X-XSS-Protection: 1; mode=block`
- `Strict-Transport-Security: max-age=31536000`
- `Content-Security-Policy: default-src 'self'`

## Token Lifespans

- **Access Token**: 15 minutes
- **Refresh Token**: 30 days (with rotation)
- **Email Verification Token**: 24 hours
- **Password Reset Token**: 1 hour
