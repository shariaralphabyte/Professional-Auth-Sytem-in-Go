# Security Best Practices

## Password Security

### Password Requirements
- Minimum 8 characters
- At least one uppercase letter (A-Z)
- At least one lowercase letter (a-z)
- At least one number (0-9)
- At least one special character (!@#$%^&*)
- Must not be found in data breaches (HIBP check)

### Password Storage
- **Algorithm**: Argon2id (memory-hard function)
- **Parameters**:
  - Memory: 64 MB
  - Iterations: 3
  - Parallelism: 2
  - Salt: 16 bytes (random per password)
  - Output: 32 bytes
- Passwords are **never** stored in plain text
- Each password has a unique random salt

## Token Security

### Access Tokens (JWT)
- **Algorithm**: RS256 (RSA with SHA-256)
- **Key Size**: 4096-bit RSA keys
- **Lifespan**: 15 minutes
- **Claims**: Minimal (user_id, email, roles)
- **Signing**: Asymmetric (private key signs, public key verifies)
- **Key Rotation**: Supported via `kid` header

### Refresh Tokens
- **Storage**: Hashed with SHA-256 before database storage
- **Lifespan**: 30 days
- **Rotation**: New token issued on every use, old token revoked
- **Device Binding**: Tied to device fingerprint
- **Replay Detection**: Automatic session termination on replay

### Token Rotation Flow
1. Client uses refresh token
2. Server validates token
3. Server generates new access + refresh tokens
4. Server revokes old refresh token
5. Server links old token to new token (audit trail)
6. If old token used again → **replay attack** → revoke all sessions

## Brute Force Protection

### Failed Login Attempts
- **Tracking**: Per email address and per IP
- **Storage**: Redis with 15-minute TTL
- **Progressive Delays**:
  - 1st attempt: No delay
  - 2nd attempt: 1 second
  - 3rd attempt: 2 seconds
  - 4th attempt: 4 seconds
  - 5th attempt: 8 seconds
  - 6th+ attempt: Account locked

### Account Lockout
- **Trigger**: 5 failed login attempts
- **Duration**: 15 minutes
- **Notification**: User should be notified via email
- **Reset**: Automatic after lockout period

## Rate Limiting

### Global Limits
- **60 requests/minute** per IP address
- Applies to all endpoints

### Endpoint-Specific Limits
- **Auth endpoints**: 10 requests/minute per IP
  - `/auth/register`
  - `/auth/login`
  - `/auth/refresh`
  - `/auth/logout`

### Implementation
- **Storage**: Redis
- **Algorithm**: Token bucket
- **Response**: HTTP 429 with `Retry-After` header

## Session Security

### Session Management
- **Storage**: Database with hashed tokens
- **Device Tracking**: Browser, OS, device type, IP
- **Concurrent Sessions**: Allowed (multi-device support)
- **Session Revocation**: User can revoke any session
- **Automatic Cleanup**: Expired sessions deleted

### Suspicious Activity Detection
- IP address changes
- Unusual device/location
- Token replay attempts
- Multiple failed login attempts

### Response to Threats
- **Token Replay**: Revoke all user sessions
- **Password Reset**: Revoke all sessions
- **Password Change**: Revoke all sessions
- **Suspicious Login**: Require MFA (if enabled)

## API Security

### HTTPS/TLS
- **Required**: All production traffic must use HTTPS
- **TLS Version**: 1.2 or higher
- **Certificate**: Valid SSL/TLS certificate
- **HSTS**: Enabled with 1-year max-age

### Security Headers
```
X-Content-Type-Options: nosniff
X-Frame-Options: DENY
X-XSS-Protection: 1; mode=block
Strict-Transport-Security: max-age=31536000; includeSubDomains
Content-Security-Policy: default-src 'self'
Referrer-Policy: strict-origin-when-cross-origin
```

### CORS Configuration
- **Production**: Whitelist specific origins
- **Development**: Allow all origins (for testing only)
- **Credentials**: Allowed with proper origin validation

## Database Security

### Connection Security
- **SSL/TLS**: Enabled in production
- **Connection Pooling**: Limited connections
- **Credentials**: Stored in environment variables
- **Principle of Least Privilege**: Database user has minimal permissions

### Data Protection
- **Passwords**: Hashed with Argon2id
- **Tokens**: Hashed with SHA-256
- **Sensitive Data**: Never logged
- **Audit Logs**: Comprehensive event tracking

### SQL Injection Prevention
- **Parameterized Queries**: All database queries use parameters
- **No String Concatenation**: Never build SQL with string concatenation
- **Input Validation**: All inputs validated before use

## Audit Logging

### Events Logged
- User registration
- Login (success and failure)
- Logout
- Token refresh
- Password change
- Password reset
- Email verification
- Session revocation
- MFA enrollment/removal
- Account lockout
- Token replay detection

### Log Data
- User ID (if available)
- Event type
- Event status (success/failure)
- IP address
- User agent
- Timestamp
- Additional metadata (JSON)

### Log Storage
- **Database**: `auth_events` table
- **Retention**: Configurable (default: indefinite)
- **Access**: Admin only

## Secrets Management

### Environment Variables
- **Never commit**: `.env` files in `.gitignore`
- **Production**: Use secrets manager (AWS Secrets Manager, HashiCorp Vault)
- **Rotation**: Regular rotation of sensitive credentials

### RSA Keys
- **Generation**: `openssl genrsa 4096`
- **Storage**: Secure file system or secrets manager
- **Permissions**: Read-only for application user
- **Rotation**: Supported via `kid` header

### Database Credentials
- **Storage**: Environment variables or secrets manager
- **Rotation**: Regular rotation recommended
- **Access**: Limited to application only

## Deployment Security

### Docker
- **Base Image**: Official minimal images (Alpine)
- **Multi-Stage Build**: Reduce attack surface
- **Non-Root User**: Run as non-root user
- **Secrets**: Use Docker secrets, not environment variables

### Network Security
- **Firewall**: Only expose necessary ports
- **Internal Services**: Database and Redis not publicly accessible
- **VPC**: Use private networks in cloud environments

### Monitoring
- **Failed Logins**: Alert on high failure rates
- **Token Replay**: Alert immediately
- **Rate Limit Hits**: Monitor for DDoS attempts
- **Database Errors**: Alert on connection issues

## Compliance Considerations

### GDPR
- **Data Minimization**: Collect only necessary data
- **Right to Erasure**: Implement user deletion
- **Data Portability**: Provide user data export
- **Consent**: Clear consent for data processing

### Password Policies
- **Complexity**: Enforced by validation
- **Expiry**: Optional password expiry
- **History**: Prevent password reuse (optional)
- **Breached Passwords**: Check against HIBP

## Incident Response

### Token Compromise
1. Revoke all affected tokens
2. Force password reset
3. Notify user
4. Investigate breach source

### Database Breach
1. Rotate all secrets
2. Force all users to reset passwords
3. Notify affected users
4. Conduct security audit

### DDoS Attack
1. Enable stricter rate limiting
2. Use CDN/WAF
3. Block malicious IPs
4. Scale infrastructure

## Security Checklist

- [ ] HTTPS enabled in production
- [ ] Strong password policy enforced
- [ ] Breached password checking enabled
- [ ] Rate limiting configured
- [ ] Account lockout enabled
- [ ] Token rotation implemented
- [ ] Audit logging enabled
- [ ] Security headers configured
- [ ] Database credentials secured
- [ ] RSA keys generated and secured
- [ ] CORS properly configured
- [ ] SQL injection prevention verified
- [ ] Secrets in environment variables
- [ ] Regular security updates
- [ ] Monitoring and alerting configured
