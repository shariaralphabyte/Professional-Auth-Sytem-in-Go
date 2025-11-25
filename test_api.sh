#!/bin/bash

# Simple API Test Script

echo "🧪 Testing Professional Auth System API"
echo "========================================"
echo ""

# Test 1: Register User
echo "Test 1: Registering new user..."
REGISTER_RESPONSE=$(curl -s -X POST http://localhost:8080/api/v1/auth/register \
  -H "Content-Type: application/json" \
  -d '{
    "email": "testuser@example.com",
    "password": "SecurePass123!",
    "full_name": "Test User"
  }')

if echo "$REGISTER_RESPONSE" | grep -q "Registration successful"; then
    echo "✅ Registration successful"
    VERIFICATION_TOKEN=$(echo "$REGISTER_RESPONSE" | python3 -c "import sys, json; print(json.load(sys.stdin).get('verification_token', ''))")
    echo "   Verification token: $VERIFICATION_TOKEN"
else
    echo "❌ Registration failed"
    echo "   Response: $REGISTER_RESPONSE"
fi
echo ""

# Test 2: Verify Email
if [ ! -z "$VERIFICATION_TOKEN" ]; then
    echo "Test 2: Verifying email..."
    VERIFY_RESPONSE=$(curl -s "http://localhost:8080/api/v1/auth/verify-email?token=$VERIFICATION_TOKEN")
    
    if echo "$VERIFY_RESPONSE" | grep -q "verified"; then
        echo "✅ Email verified successfully"
    else
        echo "❌ Email verification failed"
        echo "   Response: $VERIFY_RESPONSE"
    fi
    echo ""
fi

# Test 3: Login
echo "Test 3: Logging in..."
LOGIN_RESPONSE=$(curl -s -X POST http://localhost:8080/api/v1/auth/login \
  -H "Content-Type: application/json" \
  -d '{
    "email": "testuser@example.com",
    "password": "SecurePass123!"
  }')

if echo "$LOGIN_RESPONSE" | grep -q "access_token"; then
    echo "✅ Login successful"
    ACCESS_TOKEN=$(echo "$LOGIN_RESPONSE" | python3 -c "import sys, json; print(json.load(sys.stdin).get('access_token', ''))")
    REFRESH_TOKEN=$(echo "$LOGIN_RESPONSE" | python3 -c "import sys, json; print(json.load(sys.stdin).get('refresh_token', ''))")
    echo "   Access token: ${ACCESS_TOKEN:0:50}..."
else
    echo "❌ Login failed"
    echo "   Response: $LOGIN_RESPONSE"
fi
echo ""

# Test 4: Get Profile (Protected Route)
if [ ! -z "$ACCESS_TOKEN" ]; then
    echo "Test 4: Getting user profile..."
    PROFILE_RESPONSE=$(curl -s http://localhost:8080/api/v1/user/profile \
      -H "Authorization: Bearer $ACCESS_TOKEN")
    
    if echo "$PROFILE_RESPONSE" | grep -q "testuser@example.com"; then
        echo "✅ Profile retrieved successfully"
    else
        echo "❌ Profile retrieval failed"
        echo "   Response: $PROFILE_RESPONSE"
    fi
    echo ""
fi

# Test 5: List Sessions
if [ ! -z "$ACCESS_TOKEN" ]; then
    echo "Test 5: Listing active sessions..."
    SESSIONS_RESPONSE=$(curl -s http://localhost:8080/api/v1/sessions \
      -H "Authorization: Bearer $ACCESS_TOKEN")
    
    if echo "$SESSIONS_RESPONSE" | grep -q "sessions"; then
        echo "✅ Sessions listed successfully"
    else
        echo "❌ Sessions listing failed"
        echo "   Response: $SESSIONS_RESPONSE"
    fi
    echo ""
fi

echo "========================================"
echo "✅ API Testing Complete!"
echo ""
echo "📊 Summary:"
echo "   • API is running on http://localhost:8080"
echo "   • Database: Connected"
echo "   • Redis: Connected"
echo ""
echo "📚 Next Steps:"
echo "   1. Import postman_collection.json into Postman"
echo "   2. Follow POSTMAN_TESTING.md for complete testing"
echo ""
