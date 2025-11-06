# Media Monitoring Backend - Quick Start Guide

## ✅ Project Setup Complete!

Your Media Monitoring backend has been successfully created with the following structure:

```
medmon-be-svc/
├── cmd/main.go              # Main application entry
├── config/                  # Configuration management
├── internal/
│   ├── user/               # User management module
│   ├── auth/               # Authentication module
│   ├── client/             # Client management module
│   ├── elastic/            # Elasticsearch integration
│   ├── analytics/          # Analytics endpoints
│   └── middleware/         # HTTP middlewares (Auth & RBAC)
├── pkg/
│   ├── jwt/                # JWT token utilities
│   ├── logger/             # Logging utilities
│   └── utils/              # Helper functions
├── bin/medmon-api          # Compiled binary (42MB)
├── .env                    # Environment configuration
├── docker-compose.yml      # Docker services setup
├── Dockerfile              # Application container
├── Makefile                # Build automation
└── README.md               # Complete documentation
```

## 🚀 Running the Application

### Option 1: Run Locally (Quick)

```bash
# Run directly with Go
make run
# or
go run cmd/main.go
```

### Option 2: Run with Docker Compose (Recommended)

```bash
# Start all services (PostgreSQL, Elasticsearch, Backend)
make docker-up

# View logs
make docker-logs

# Stop services
make docker-down
```

### Option 3: Run Binary

```bash
# Build and run
make build
./bin/medmon-api
```

## 📝 Current Configuration

Based on your `.env` file:

- **Server**: http://localhost:8080
- **Database**: PostgreSQL at `alien:54320`
- **Elasticsearch**: https://elastico.sentimind.web.id/
- **JWT Secret**: Configured ✓

## 🔑 First Steps

### 1. Start the Application

```bash
make run
```

### 2. Check Health

```bash
curl http://localhost:8080/health
```

Expected response:
```json
{"status":"ok"}
```

### 3. Register First SuperAdmin User

```bash
curl -X POST http://localhost:8080/api/auth/register \
  -H "Content-Type: application/json" \
  -d '{
    "email": "admin@medmon.com",
    "password": "Admin123!",
    "full_name": "System Administrator",
    "role": "superadmin",
    "organization": "MediaMonitoring"
  }'
```

### 4. Login

```bash
curl -X POST http://localhost:8080/api/auth/login \
  -H "Content-Type: application/json" \
  -d '{
    "email": "admin@medmon.com",
    "password": "Admin123!"
  }'
```

Save the `access_token` from the response!

### 5. Test Search Endpoint

```bash
curl -X GET "http://localhost:8080/api/search?query=Pramono&page=1&page_size=10" \
  -H "Authorization: Bearer YOUR_ACCESS_TOKEN_HERE"
```

## 📊 Available Endpoints

### Public Endpoints
- `GET /health` - Health check
- `POST /api/auth/login` - User login
- `POST /api/auth/register` - Register user (superadmin only in production)

### Protected Endpoints (Require JWT)
- `GET /api/users` - List all users (SuperAdmin)
- `POST /api/clients` - Create client (SuperAdmin)
- `GET /api/clients` - List clients (SuperAdmin)
- `GET /api/analytics/trend` - Get news trend
- `GET /api/analytics/sentiment` - Get sentiment analysis
- `GET /api/analytics/media` - Get top media sources
- `GET /api/search` - Search news articles

## 🧪 Testing the API

### Example 1: Get Sentiment Analysis
```bash
curl -X GET "http://localhost:8080/api/analytics/sentiment?start_date=2025-01-01&end_date=2025-01-31&keyword=Jakarta" \
  -H "Authorization: Bearer YOUR_TOKEN"
```

### Example 2: Get Trend Data
```bash
curl -X GET "http://localhost:8080/api/analytics/trend?start_date=2025-01-01&end_date=2025-01-31" \
  -H "Authorization: Bearer YOUR_TOKEN"
```

### Example 3: Get Top Media Sources
```bash
curl -X GET "http://localhost:8080/api/analytics/media?limit=10" \
  -H "Authorization: Bearer YOUR_TOKEN"
```

## 🔧 Development Commands

```bash
# Build the project
make build

# Run tests
make test

# Format code
make fmt

# Tidy dependencies
make tidy

# Build Docker image
make docker-build

# Start Docker services
make docker-up

# Stop Docker services
make docker-down

# View logs
make docker-logs
```

## 📦 Database Schema

The application will automatically create these tables on first run:

### Users Table
- `id` (UUID) - Primary key
- `email` (VARCHAR) - Unique, for login
- `password_hash` (TEXT) - Bcrypt hashed
- `full_name` (VARCHAR)
- `role` (VARCHAR) - 'superadmin' or 'client'
- `organization` (VARCHAR)
- `created_at`, `last_login`, `deleted_at` (TIMESTAMP)

### Clients Table
- `id` (UUID) - Primary key
- `name` (VARCHAR) - Client/brand name
- `contact_email` (VARCHAR)
- `created_by` (UUID) - FK to users
- `created_at`, `updated_at`, `deleted_at` (TIMESTAMP)

## 🔒 Security Features

✅ JWT Authentication (Access + Refresh tokens)
✅ Bcrypt password hashing
✅ Role-based access control (SuperAdmin/Client)
✅ Protected routes with middleware
✅ CORS enabled

## 🐛 Troubleshooting

### Port Already in Use
```bash
# Change SERVER_PORT in .env
SERVER_PORT=8081
```

### Database Connection Failed
```bash
# Verify PostgreSQL is running
# Check DB_HOST, DB_PORT, DB_USER, DB_PASSWORD in .env
```

### Elasticsearch Connection Failed
```bash
# Verify ES_ADDRESSES is correct
# Check ES_USERNAME and ES_PASSWORD
# Test: curl -u elastic:password https://your-es-url
```

## 📚 Next Steps

1. ✅ Backend is built and ready!
2. 🔄 Start the server with `make run`
3. 🔑 Register your first admin user
4. 🧪 Test the endpoints with curl or Postman
5. 🎨 Connect your frontend application
6. 📊 Import sample data to Elasticsearch
7. 🚀 Deploy to production

## 🆘 Need Help?

- Check `README.md` for complete documentation
- Review API examples in this file
- Check logs with `make docker-logs`
- Verify `.env` configuration

## 🎉 You're All Set!

Your Media Monitoring backend is ready to handle:
- User authentication and management
- News search and analytics
- Sentiment analysis
- Trend tracking
- Client management

Start the server and begin building your media monitoring platform! 🚀
