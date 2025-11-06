# Media Monitoring Backend Service

> 🧩 **Backend:** Golang + Fiber v3 + PostgreSQL + Elasticsearch

REST API for media monitoring system with JWT authentication, user management, news search, and analytics.

## 🎯 Features

- 🔑 JWT Authentication (Access + Refresh tokens)
- 👥 User Management (SuperAdmin & Client roles)
- 🔎 Full-text news search with Elasticsearch
- 📊 Analytics endpoints (Sentiment, Trending, Top Media)
- 🎨 Role-based access control
- 🐳 Docker support

## 🧰 Tech Stack

| Layer          | Technology                 |
| -------------- | -------------------------- |
| Framework      | Fiber v3                   |
| ORM            | GORM                       |
| Database       | PostgreSQL 15              |
| Search Engine  | Elasticsearch 8+           |
| Authentication | JWT (golang-jwt)           |
| Config         | Viper                      |
| Logger         | Zap                        |
| Containerization | Docker & Docker Compose |

## 📦 Project Structure

```
medmon-be-svc/
├── cmd/
│   └── main.go                 # Application entry point
├── config/
│   └── config.go               # Configuration management
├── internal/
│   ├── user/                   # User domain
│   │   ├── handler.go
│   │   ├── model.go
│   │   ├── repository.go
│   │   └── service.go
│   ├── auth/                   # Authentication
│   │   └── handler.go
│   ├── client/                 # Client management
│   │   ├── handler.go
│   │   ├── model.go
│   │   ├── repository.go
│   │   └── service.go
│   ├── elastic/                # Elasticsearch integration
│   │   ├── client.go
│   │   ├── query.go
│   │   └── model.go
│   ├── analytics/              # Analytics endpoints
│   │   └── handler.go
│   └── middleware/             # HTTP middlewares
│       ├── auth.go
│       └── roles.go
├── pkg/
│   ├── jwt/                    # JWT utilities
│   ├── logger/                 # Logging utilities
│   └── utils/                  # Common utilities
├── go.mod
├── go.sum
├── Dockerfile
├── docker-compose.yml
└── .env.example
```

## 🚀 Quick Start

### Prerequisites

- Go 1.21+
- PostgreSQL 15+
- Elasticsearch 8+
- Docker & Docker Compose (optional)

### Installation

1. **Clone the repository**
```bash
git clone <repository-url>
cd medmon-be-svc
```

2. **Copy environment file**
```bash
cp .env.example .env
```

3. **Edit `.env` file with your configurations**

4. **Install dependencies**
```bash
go mod download
```

5. **Run the application**
```bash
go run cmd/main.go
```

### Using Docker Compose

```bash
# Start all services (PostgreSQL, Elasticsearch, Backend)
docker-compose up -d

# View logs
docker-compose logs -f backend

# Stop all services
docker-compose down
```

## 🛠️ API Endpoints

### Authentication

| Endpoint             | Method | Description              | Access  |
| -------------------- | ------ | ------------------------ | ------- |
| `/api/auth/login`    | POST   | Login with credentials   | Public  |
| `/api/auth/register` | POST   | Register new user        | Public* |

*Only superadmin can register users in production

### User Management

| Endpoint           | Method | Description      | Access     |
| ------------------ | ------ | ---------------- | ---------- |
| `/api/users`       | GET    | Get all users    | SuperAdmin |
| `/api/users/:id`   | GET    | Get user by ID   | SuperAdmin |
| `/api/users/:id`   | PUT    | Update user      | SuperAdmin |
| `/api/users/:id`   | DELETE | Delete user      | SuperAdmin |

### Client Management

| Endpoint             | Method | Description        | Access     |
| -------------------- | ------ | ------------------ | ---------- |
| `/api/clients`       | POST   | Create new client  | SuperAdmin |
| `/api/clients`       | GET    | Get all clients    | SuperAdmin |
| `/api/clients/:id`   | GET    | Get client by ID   | SuperAdmin |
| `/api/clients/:id`   | PUT    | Update client      | SuperAdmin |
| `/api/clients/:id`   | DELETE | Delete client      | SuperAdmin |

### Analytics

| Endpoint                    | Method | Description              | Access        |
| --------------------------- | ------ | ------------------------ | ------------- |
| `/api/analytics/trend`      | GET    | Get trend per day        | Authenticated |
| `/api/analytics/sentiment`  | GET    | Get sentiment distribution | Authenticated |
| `/api/analytics/media`      | GET    | Get top media sources    | Authenticated |
| `/api/search`               | GET    | Search news articles     | Authenticated |

### Health Check

| Endpoint  | Method | Description | Access |
| --------- | ------ | ----------- | ------ |
| `/health` | GET    | Health check | Public |

## 📝 API Examples

### Login
```bash
curl -X POST http://localhost:8080/api/auth/login \
  -H "Content-Type: application/json" \
  -d '{
    "email": "admin@example.com",
    "password": "password123"
  }'
```

### Register User (SuperAdmin only)
```bash
curl -X POST http://localhost:8080/api/auth/register \
  -H "Content-Type: application/json" \
  -d '{
    "email": "user@example.com",
    "password": "password123",
    "full_name": "John Doe",
    "role": "client",
    "organization": "ABC Corp"
  }'
```

### Search News
```bash
curl -X GET "http://localhost:8080/api/search?query=Pramono&page=1&page_size=10" \
  -H "Authorization: Bearer YOUR_ACCESS_TOKEN"
```

### Get Sentiment Analysis
```bash
curl -X GET "http://localhost:8080/api/analytics/sentiment?start_date=2025-01-01&end_date=2025-01-31&keyword=Jakarta" \
  -H "Authorization: Bearer YOUR_ACCESS_TOKEN"
```

### Get Trend
```bash
curl -X GET "http://localhost:8080/api/analytics/trend?start_date=2025-01-01&end_date=2025-01-31" \
  -H "Authorization: Bearer YOUR_ACCESS_TOKEN"
```

### Get Top Media
```bash
curl -X GET "http://localhost:8080/api/analytics/media?limit=10" \
  -H "Authorization: Bearer YOUR_ACCESS_TOKEN"
```

## 🗄️ Database Schema

### Users Table
```sql
CREATE TABLE users (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    email VARCHAR(255) UNIQUE NOT NULL,
    password_hash TEXT NOT NULL,
    full_name VARCHAR(255) NOT NULL,
    role VARCHAR(20) NOT NULL, -- 'superadmin' or 'client'
    organization VARCHAR(255),
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    last_login TIMESTAMP,
    deleted_at TIMESTAMP
);
```

### Clients Table
```sql
CREATE TABLE clients (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name VARCHAR(255) NOT NULL,
    contact_email VARCHAR(255),
    created_by UUID REFERENCES users(id),
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    deleted_at TIMESTAMP
);
```

## 🔐 Environment Variables

```env
# Server
SERVER_PORT=8080
SERVER_HOST=0.0.0.0
ENV=development

# Database
DB_HOST=localhost
DB_PORT=5432
DB_USER=postgres
DB_PASSWORD=postgres
DB_NAME=medmon
DB_SSLMODE=disable

# Elasticsearch
ES_ADDRESSES=http://localhost:9200
ES_USERNAME=elastic
ES_PASSWORD=changeme
ES_INDEX_PREFIX=online-news

# JWT
JWT_SECRET=your-secret-key-change-this
JWT_ACCESS_EXPIRY=15m
JWT_REFRESH_EXPIRY=7d

# Logging
LOG_LEVEL=info
```

## 🧪 Testing

```bash
# Run tests
go test ./...

# Run tests with coverage
go test -cover ./...

# Run specific package tests
go test ./internal/user/...
```

## 📚 Development

### Adding New Endpoints

1. Create handler in appropriate package
2. Add route in `cmd/main.go`
3. Add middleware if needed
4. Update documentation

### Code Structure

- **cmd/**: Application entry points
- **config/**: Configuration management
- **internal/**: Private application code
  - Each domain has: model, repository, service, handler
- **pkg/**: Public reusable packages

## 🐛 Troubleshooting

### Elasticsearch Connection Issues
```bash
# Check Elasticsearch status
curl http://localhost:9200

# Check indices
curl http://localhost:9200/_cat/indices?v
```

### Database Migration Issues
```bash
# GORM auto-migrates on startup
# For manual migration, use GORM migrator
```

## 📄 License

MIT License

## 👥 Contributors

- Your Name

## 📧 Contact

For issues and questions, please open an issue on GitHub.
