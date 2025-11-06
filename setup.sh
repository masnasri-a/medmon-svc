#!/bin/bash

# Media Monitoring Backend Setup Script
# This script helps set up the backend for first-time use

set -e

echo "🚀 Media Monitoring Backend Setup"
echo "=================================="
echo ""

# Check if Go is installed
if ! command -v go &> /dev/null; then
    echo "❌ Go is not installed. Please install Go 1.21+ first."
    exit 1
fi

echo "✅ Go $(go version | awk '{print $3}') detected"

# Check if .env exists
if [ ! -f .env ]; then
    echo "⚠️  .env file not found. Creating from .env.example..."
    cp .env.example .env
    echo "✅ .env file created. Please update it with your configuration."
else
    echo "✅ .env file exists"
fi

# Install dependencies
echo ""
echo "📦 Installing dependencies..."
go mod download
go mod tidy

# Build the application
echo ""
echo "🔨 Building application..."
mkdir -p bin
go build -o bin/medmon-api cmd/main.go

if [ -f bin/medmon-api ]; then
    echo "✅ Build successful! Binary created at bin/medmon-api"
else
    echo "❌ Build failed!"
    exit 1
fi

# Check if PostgreSQL is accessible
echo ""
echo "🔍 Checking database connection..."
DB_HOST=$(grep DB_HOST .env | cut -d '=' -f2)
DB_PORT=$(grep DB_PORT .env | cut -d '=' -f2)

if command -v nc &> /dev/null; then
    if nc -z -w5 $DB_HOST $DB_PORT 2>/dev/null; then
        echo "✅ Database is accessible at $DB_HOST:$DB_PORT"
    else
        echo "⚠️  Database is not accessible at $DB_HOST:$DB_PORT"
        echo "   Make sure PostgreSQL is running or update .env configuration"
    fi
else
    echo "⚠️  'nc' command not found. Skipping database connection check."
fi

# Check if Elasticsearch is accessible
echo ""
echo "🔍 Checking Elasticsearch connection..."
ES_URL=$(grep ES_ADDRESSES .env | cut -d '=' -f2)

if command -v curl &> /dev/null; then
    ES_USER=$(grep ES_USERNAME .env | cut -d '=' -f2)
    ES_PASS=$(grep ES_PASSWORD .env | cut -d '=' -f2)
    
    if curl -s -k -u "$ES_USER:$ES_PASS" "$ES_URL" > /dev/null 2>&1; then
        echo "✅ Elasticsearch is accessible at $ES_URL"
    else
        echo "⚠️  Elasticsearch is not accessible at $ES_URL"
        echo "   Make sure Elasticsearch is running or update .env configuration"
    fi
else
    echo "⚠️  'curl' command not found. Skipping Elasticsearch connection check."
fi

echo ""
echo "🎉 Setup Complete!"
echo ""
echo "Next steps:"
echo "1. Review and update .env file with your configuration"
echo "2. Start the server with: make run"
echo "3. Or run the binary: ./bin/medmon-api"
echo "4. Check health: curl http://localhost:8080/health"
echo ""
echo "📖 See QUICKSTART.md for API examples and usage guide"
echo ""
