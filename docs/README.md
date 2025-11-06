# 📚 API Documentation

Media Monitoring API menggunakan OpenAPI 3.0 specification dengan Scalar UI untuk documentation yang interaktif.

## 🌐 Akses Documentation

Setelah server berjalan, akses dokumentasi API di:

```
http://localhost:8080/docs
```

## 📖 Features Documentation

### Interactive API Explorer
- ✅ **Try it out** - Test endpoints langsung dari browser
- ✅ **Authentication** - Masukkan JWT token untuk test protected endpoints
- ✅ **Request/Response Examples** - Lihat contoh request dan response
- ✅ **Schema Definitions** - Dokumentasi lengkap untuk semua data models

### Available Endpoints

#### Public Endpoints
- `GET /health` - Health check
- `POST /api/auth/login` - Login
- `POST /api/auth/register` - Register user

#### Protected Endpoints (Require Authentication)

**Users Management** (SuperAdmin only)
- `GET /api/users` - List all users
- `GET /api/users/{id}` - Get user by ID
- `PUT /api/users/{id}` - Update user
- `DELETE /api/users/{id}` - Delete user

**Clients Management** (SuperAdmin only)
- `GET /api/clients` - List all clients
- `POST /api/clients` - Create new client
- `GET /api/clients/{id}` - Get client by ID
- `PUT /api/clients/{id}` - Update client
- `DELETE /api/clients/{id}` - Delete client

**Analytics** (Authenticated users)
- `GET /api/analytics/trend` - Get news trend per day
- `GET /api/analytics/sentiment` - Get sentiment distribution
- `GET /api/analytics/media` - Get top media sources

**Search** (Authenticated users)
- `GET /api/search` - Search news articles with filters

## 🔐 Authentication di Documentation

1. **Login dulu** menggunakan endpoint `/api/auth/login`
2. **Copy access token** dari response
3. **Klik tombol "Authorize"** di bagian atas documentation
4. **Paste token** (format: `Bearer YOUR_TOKEN`)
5. Sekarang Anda bisa test protected endpoints!

## 📝 Example Workflow

### 1. Register SuperAdmin (First time)
```bash
POST /api/auth/register
{
  "email": "admin@medmon.com",
  "password": "Password123!",
  "full_name": "System Administrator",
  "role": "superadmin"
}
```

### 2. Login
```bash
POST /api/auth/login
{
  "email": "admin@medmon.com",
  "password": "Password123!"
}
```

Response:
```json
{
  "data": {
    "access_token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...",
    "refresh_token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...",
    "user": {
      "id": "uuid",
      "email": "admin@medmon.com",
      "full_name": "System Administrator",
      "role": "superadmin"
    }
  }
}
```

### 3. Use Token
Add to Authorization header:
```
Authorization: Bearer eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...
```

### 4. Search News
```bash
GET /api/search?query=Pramono&page=1&page_size=10&sentiment=positif
```

## 🛠️ OpenAPI Specification

File OpenAPI spec tersedia di:
- **YAML**: `/docs/openapi.yaml`
- **View**: http://localhost:8080/docs

Anda bisa import file `openapi.yaml` ke:
- Postman
- Insomnia
- Swagger Editor
- API testing tools lainnya

## 📊 Response Format

### Success Response
```json
{
  "data": {
    // Response data here
  }
}
```

### Error Response
```json
{
  "error": "Error message here"
}
```

## 🔍 Search Parameters

### Query Parameters for `/api/search`

| Parameter | Type | Description | Example |
|-----------|------|-------------|---------|
| query | string | Search keyword | `Pramono` |
| start_date | string | Start date (YYYY-MM-DD) | `2025-01-01` |
| end_date | string | End date (YYYY-MM-DD) | `2025-01-31` |
| sentiment | string | Filter by sentiment | `positif`, `negatif`, `netral` |
| sources | string | Filter by source | `kompasid` |
| page | integer | Page number | `1` |
| page_size | integer | Results per page | `10` |

### Query Parameters for Analytics

| Parameter | Type | Description |
|-----------|------|-------------|
| start_date | string | Start date filter |
| end_date | string | End date filter |
| keyword | string | Keyword filter |
| limit | integer | Limit results (for media endpoint) |

## 🎨 Customizing Documentation

File documentation ada di:
- `docs/index.html` - Scalar UI page
- `docs/openapi.yaml` - OpenAPI specification

Untuk update documentation:
1. Edit `docs/openapi.yaml`
2. Restart server
3. Refresh `/docs` page

## 📱 Mobile Testing

Documentation juga responsive untuk mobile devices!

## 🚀 Production Deployment

Untuk production:

1. Update `servers` section di `openapi.yaml`:
```yaml
servers:
  - url: https://api.your-domain.com
    description: Production server
```

2. Tambahkan proper CORS settings
3. Gunakan HTTPS
4. Update JWT secrets

## 💡 Tips

1. **Test di Documentation** sebelum implement di frontend
2. **Save tokens** untuk development
3. **Check error responses** untuk debugging
4. **Use page_size** untuk optimize performance
5. **Filter by date range** untuk specific analysis

## 🔗 Links

- Main README: [../README.md](../README.md)
- Quick Start: [../QUICKSTART.md](../QUICKSTART.md)
- Postman Collection: [../postman_collection.json](../postman_collection.json)

## 🆘 Troubleshooting

### Documentation tidak load?
- Pastikan server running di port 8080
- Check browser console untuk errors
- Pastikan file `docs/` ada dan accessible

### Token authentication tidak work?
- Pastikan format: `Bearer YOUR_TOKEN`
- Check token belum expired (15 menit)
- Login ulang untuk dapat token baru

### Endpoint returns 403?
- Check role Anda (superadmin/client)
- Beberapa endpoint hanya untuk superadmin
- Verify JWT token valid

---

**Happy Testing! 🎉**

Dokumentasi ini auto-generated dari OpenAPI specification dan selalu up-to-date dengan API endpoints.
