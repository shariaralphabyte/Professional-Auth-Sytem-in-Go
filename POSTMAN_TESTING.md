# Postman Testing Guide

## Step 1: Import Postman Collection

1. Open Postman
2. Click **Import** button (top left)
3. Click **Upload Files**
4. Select `postman_collection.json` from your project directory
5. Click **Import**

You should see a collection named **"Professional Auth System API"** in your sidebar.

## Step 2: Verify Collection Variables

1. Click on the collection name
2. Go to **Variables** tab
3. Verify these variables are set:

| Variable | Current Value |
|----------|---------------|
| base_url | http://localhost:8080 |
| user_email | test@example.com |
| user_password | SecurePass123! |

## Step 3: Test Flow (Complete User Journey)

### 3.1 Register New User

1. Expand **Authentication** folder
2. Click **Register**
3. Click **Send**

**Expected Result (201 Created):**
```json
{
  "message": "Registration successful. Please verify your email.",
  "user": {
    "id": "uuid-here",
    "email": "test@example.com",
    "full_name": "Test User",
    "is_email_verified": false
  },
  "verification_token": "token-here"
}
```

✅ The `verification_token` is automatically saved to collection variables.

### 3.2 Verify Email

1. Click **Verify Email** request
2. Click **Send**

**Expected Result (200 OK):**
```json
{
  "message": "Email verified successfully"
}
```

### 3.3 Login

1. Click **Login** request
2. Click **Send**

**Expected Result (200 OK):**
```json
{
  "access_token": "eyJhbGciOiJSUzI1NiIs...",
  "refresh_token": "random-secure-token",
  "expires_in": 900,
  "token_type": "Bearer",
  "user": {
    "id": "uuid-here",
    "email": "test@example.com",
    "full_name": "Test User",
    "is_email_verified": true
  }
}
```

✅ Both tokens are automatically saved to collection variables.

### 3.4 Get User Profile (Protected Route)

1. Expand **User Management** folder
2. Click **Get Profile**
3. Click **Send**

**Expected Result (200 OK):**
```json
{
  "id": "uuid-here",
  "email": "test@example.com",
  "full_name": "Test User",
  "is_email_verified": true,
  "is_active": true,
  "last_login_at": "2024-01-01T00:00:00Z",
  "created_at": "2024-01-01T00:00:00Z"
}
```

### 3.5 Update Profile

1. Click **Update Profile**
2. Modify the request body if desired
3. Click **Send**

**Expected Result (200 OK):**
```json
{
  "message": "Profile updated successfully"
}
```

### 3.6 List Active Sessions

1. Expand **Session Management** folder
2. Click **List Active Sessions**
3. Click **Send**

**Expected Result (200 OK):**
```json
{
  "sessions": [
    {
      "id": "session-uuid",
      "device_name": "Chrome on macOS",
      "device_type": "desktop",
      "browser": "Chrome 120",
      "os": "macOS",
      "ip_address": "127.0.0.1",
      "last_used_at": "2024-01-01 12:00:00",
      "created_at": "2024-01-01 10:00:00",
      "is_current": true
    }
  ]
}
```

✅ The first `session_id` is automatically saved.

### 3.7 Refresh Token

1. Go back to **Authentication** folder
2. Click **Refresh Token**
3. Click **Send**

**Expected Result (200 OK):**
```json
{
  "access_token": "new-access-token",
  "refresh_token": "new-refresh-token",
  "expires_in": 900,
  "token_type": "Bearer"
}
```

✅ New tokens automatically replace old ones.

### 3.8 Change Password

1. Go to **User Management** folder
2. Click **Change Password**
3. Click **Send**

**Expected Result (200 OK):**
```json
{
  "message": "Password changed successfully. Please login again."
}
```

⚠️ All sessions are revoked. You need to login again.

### 3.9 Request Password Reset

1. Click **Request Password Reset**
2. Click **Send**

**Expected Result (200 OK):**
```json
{
  "message": "If the email exists, a password reset link has been sent",
  "reset_token": "reset-token-here"
}
```

✅ The `reset_token` is automatically saved.

### 3.10 Confirm Password Reset

1. Click **Confirm Password Reset**
2. Click **Send**

**Expected Result (200 OK):**
```json
{
  "message": "Password reset successfully. Please login with your new password."
}
```

### 3.11 Logout

1. Go to **Authentication** folder
2. Click **Logout**
3. Click **Send**

**Expected Result (200 OK):**
```json
{
  "message": "Logged out successfully"
}
```

## Step 4: Test Security Features

### 4.1 Test Rate Limiting

1. Click **Login** request
2. Click **Send** rapidly 15 times

**Expected Result (429 Too Many Requests):**
```json
{
  "error": "Rate limit exceeded"
}
```

### 4.2 Test Brute Force Protection

1. Modify **Login** request with wrong password
2. Click **Send** 6 times

**Expected Result (401 Unauthorized):**
```json
{
  "error": "account temporarily locked due to too many failed attempts, try again in 15m0s"
}
```

### 4.3 Test Invalid Token

1. Modify `access_token` variable to "invalid-token"
2. Click **Get Profile**
3. Click **Send**

**Expected Result (401 Unauthorized):**
```json
{
  "error": "Invalid or expired token"
}
```

### 4.4 Test Token Replay Attack

1. Login and save the refresh token
2. Use refresh token once (get new tokens)
3. Try to use the OLD refresh token again

**Expected Result (401 Unauthorized):**
```json
{
  "error": "token replay detected, all sessions have been revoked"
}
```

## Step 5: Test Utility Endpoints

### 5.1 Health Check

1. Expand **Utility** folder
2. Click **Health Check**
3. Click **Send**

**Expected Result (200 OK):**
```json
{
  "status": "healthy",
  "checks": {
    "database": "ok",
    "redis": "ok"
  }
}
```

### 5.2 Get JWKS

1. Click **Get JWKS**
2. Click **Send**

**Expected Result (200 OK):**
```json
{
  "keys": [
    {
      "kid": "default-key-1",
      "kty": "RSA",
      "alg": "RS256",
      "use": "sig",
      "n": "base64-encoded-modulus",
      "e": "base64-encoded-exponent"
    }
  ]
}
```

## Step 6: Run All Tests

1. Click on collection name
2. Click **Run** button
3. Click **Run Professional Auth System API**
4. Watch all tests execute automatically

**Expected Result:**
- All tests should pass ✅
- Green checkmarks for all assertions
- Automatic token management working

## Common Issues & Solutions

### Issue: 401 Unauthorized on Protected Routes

**Solution:**
1. Make sure you've logged in first
2. Check that `access_token` variable is set
3. Token expires in 15 minutes - login again if expired

### Issue: 400 Bad Request

**Solution:**
1. Check request body format
2. Verify all required fields are present
3. Check password meets requirements (8+ chars, uppercase, lowercase, number, special char)

### Issue: Connection Refused

**Solution:**
1. Make sure Docker containers are running: `docker-compose ps`
2. Check API is accessible: `curl http://localhost:8080/health`
3. Verify `base_url` variable is `http://localhost:8080`

### Issue: Email Already Registered

**Solution:**
1. Use a different email in the Register request
2. Or change `user_email` variable to a new email

## Test Scenarios Checklist

- [ ] Register new user
- [ ] Verify email
- [ ] Login successfully
- [ ] Get user profile
- [ ] Update profile
- [ ] List active sessions
- [ ] Refresh access token
- [ ] Change password
- [ ] Request password reset
- [ ] Confirm password reset
- [ ] Revoke specific session
- [ ] Revoke all sessions
- [ ] Logout
- [ ] Test rate limiting
- [ ] Test brute force protection
- [ ] Test invalid token
- [ ] Test token replay
- [ ] Health check
- [ ] JWKS endpoint

## Tips for Testing

1. **Use Collection Runner**: Run all tests automatically
2. **Check Console**: View detailed request/response in Postman console
3. **Monitor Logs**: Keep `docker-compose logs -f app` running in terminal
4. **Test Assertions**: All requests have built-in test scripts
5. **Environment Variables**: Tokens are managed automatically

## Next Steps

After successful testing:
1. Review the code in your IDE
2. Check database tables: `docker-compose exec postgres psql -U authuser -d auth_system`
3. Monitor metrics: http://localhost:9090 (Prometheus)
4. Review audit logs in `auth_events` table
5. Deploy to production following `docs/DEPLOYMENT.md`

---

**🎉 Happy Testing!**

If you encounter any issues, check:
- Docker containers are running
- Database migrations completed
- RSA keys are generated
- `.env` file is configured
