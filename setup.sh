#!/bin/bash

# Professional Auth System - Quick Setup Script
# This script sets up and starts the authentication system

set -e  # Exit on error

echo "🚀 Professional Auth System - Quick Setup"
echo "=========================================="
echo ""

# Step 1: Check Docker is running
echo "Step 1: Checking Docker..."
if ! docker info > /dev/null 2>&1; then
    echo "❌ Docker is not running. Please start Docker Desktop and try again."
    exit 1
fi
echo "✅ Docker is running"
echo ""

# Step 2: Generate RSA keys
echo "Step 2: Generating RSA keys..."
if [ ! -d "keys" ]; then
    mkdir -p keys
fi

if [ ! -f "keys/private.pem" ]; then
    openssl genrsa -out keys/private.pem 4096 2>/dev/null
    openssl rsa -in keys/private.pem -pubout -out keys/public.pem 2>/dev/null
    echo "✅ RSA keys generated"
else
    echo "✅ RSA keys already exist"
fi
echo ""

# Step 3: Create .env file if it doesn't exist
echo "Step 3: Checking environment configuration..."
if [ ! -f ".env" ]; then
    cp .env.example .env
    echo "✅ Created .env file from template"
else
    echo "✅ .env file already exists"
fi
echo ""

# Step 4: Start Docker services
echo "Step 4: Starting Docker services..."
docker-compose down > /dev/null 2>&1 || true
docker-compose up -d
echo "✅ Docker services started"
echo ""

# Step 5: Wait for services to be ready
echo "Step 5: Waiting for services to be ready..."
echo "   Waiting for PostgreSQL..."
sleep 5

# Check if PostgreSQL is ready
for i in {1..30}; do
    if docker-compose exec -T postgres pg_isready -U authuser > /dev/null 2>&1; then
        echo "   ✅ PostgreSQL is ready"
        break
    fi
    if [ $i -eq 30 ]; then
        echo "   ❌ PostgreSQL failed to start"
        exit 1
    fi
    sleep 1
done

echo "   Waiting for Redis..."
for i in {1..30}; do
    if docker-compose exec -T redis redis-cli ping > /dev/null 2>&1; then
        echo "   ✅ Redis is ready"
        break
    fi
    if [ $i -eq 30 ]; then
        echo "   ❌ Redis failed to start"
        exit 1
    fi
    sleep 1
done

echo "   Waiting for API..."
sleep 3
for i in {1..30}; do
    if curl -s http://localhost:8080/health > /dev/null 2>&1; then
        echo "   ✅ API is ready"
        break
    fi
    if [ $i -eq 30 ]; then
        echo "   ❌ API failed to start"
        echo "   Check logs with: docker-compose logs app"
        exit 1
    fi
    sleep 1
done
echo ""

# Step 6: Run database migrations
echo "Step 6: Running database migrations..."
if docker-compose exec -T postgres psql -U authuser -d auth_system -f /docker-entrypoint-initdb.d/001_initial_schema.up.sql > /dev/null 2>&1; then
    echo "✅ Database migrations completed"
else
    echo "⚠️  Migrations may have already been run (this is OK)"
fi
echo ""

# Step 7: Test the API
echo "Step 7: Testing API..."
HEALTH_CHECK=$(curl -s http://localhost:8080/health)
if echo "$HEALTH_CHECK" | grep -q "healthy"; then
    echo "✅ API is healthy and responding"
else
    echo "❌ API health check failed"
    exit 1
fi
echo ""

# Success!
echo "=========================================="
echo "✅ Setup Complete!"
echo "=========================================="
echo ""
echo "📊 Services Running:"
echo "   • API:        http://localhost:8080"
echo "   • Health:     http://localhost:8080/health"
echo "   • JWKS:       http://localhost:8080/.well-known/jwks.json"
echo "   • Prometheus: http://localhost:9090"
echo ""
echo "📚 Next Steps:"
echo "   1. Import postman_collection.json into Postman"
echo "   2. Follow POSTMAN_TESTING.md for testing guide"
echo "   3. View logs: docker-compose logs -f app"
echo ""
echo "🛑 To stop: docker-compose down"
echo ""
