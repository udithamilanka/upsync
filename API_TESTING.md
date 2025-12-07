# API Testing Guide

Quick reference for testing the Upsync API endpoints using curl.

## Prerequisites

1. Start PostgreSQL and create the database
2. Run database migrations
3. Start the API server: `go run cmd/api/main.go`

## Test Sequence

### 1. Health Check

```bash
curl http://localhost:8080/health
```

### 2. Register a New User

```bash
curl -X POST http://localhost:8080/api/v1/auth/register \
  -H "Content-Type: application/json" \
  -d '{
    "email": "test@example.com",
    "password": "password123"
  }'
```

Save the `access_token` and `refresh_token` from the response.

### 3. Login

```bash
curl -X POST http://localhost:8080/api/v1/auth/login \
  -H "Content-Type: application/json" \
  -d '{
    "email": "test@example.com",
    "password": "password123"
  }'
```

### 4. Get User Profile (Protected)

Replace `<ACCESS_TOKEN>` with the token from register/login:

```bash
curl http://localhost:8080/api/v1/users/me \
  -H "Authorization: Bearer <ACCESS_TOKEN>"
```

### 5. Refresh Access Token

Replace `<REFRESH_TOKEN>` with the refresh token:

```bash
curl -X POST http://localhost:8080/api/v1/auth/refresh \
  -H "Content-Type: application/json" \
  -d '{
    "refresh_token": "<REFRESH_TOKEN>"
  }'
```

### 6. Logout

```bash
curl -X POST http://localhost:8080/api/v1/auth/logout \
  -H "Content-Type: application/json" \
  -d '{
    "refresh_token": "<REFRESH_TOKEN>"
  }'
```

## Testing Error Cases

### Invalid Credentials

```bash
curl -X POST http://localhost:8080/api/v1/auth/login \
  -H "Content-Type: application/json" \
  -d '{
    "email": "test@example.com",
    "password": "wrongpassword"
  }'
```

### Missing Authorization Header

```bash
curl http://localhost:8080/api/v1/users/me
```

### Invalid Token

```bash
curl http://localhost:8080/api/v1/users/me \
  -H "Authorization: Bearer invalid-token"
```

### Duplicate Email Registration

```bash
curl -X POST http://localhost:8080/api/v1/auth/register \
  -H "Content-Type: application/json" \
  -d '{
    "email": "test@example.com",
    "password": "password123"
  }'
```

### Invalid Email Format

```bash
curl -X POST http://localhost:8080/api/v1/auth/register \
  -H "Content-Type: application/json" \
  -d '{
    "email": "not-an-email",
    "password": "password123"
  }'
```

### Password Too Short

```bash
curl -X POST http://localhost:8080/api/v1/auth/register \
  -H "Content-Type: application/json" \
  -d '{
    "email": "new@example.com",
    "password": "short"
  }'
```

## Using httpie (Alternative)

If you have httpie installed, you can use these cleaner commands:

### Register
```bash
http POST :8080/api/v1/auth/register email=test@example.com password=password123
```

### Login
```bash
http POST :8080/api/v1/auth/login email=test@example.com password=password123
```

### Get Profile
```bash
http :8080/api/v1/users/me "Authorization: Bearer <ACCESS_TOKEN>"
```

### Refresh Token
```bash
http POST :8080/api/v1/auth/refresh refresh_token=<REFRESH_TOKEN>
```

### Logout
```bash
http POST :8080/api/v1/auth/logout refresh_token=<REFRESH_TOKEN>
```

## Using Postman

1. Import the endpoints as a new collection
2. Create environment variables for `base_url`, `access_token`, and `refresh_token`
3. Use tests to automatically save tokens after login/register:

```javascript
// In the Tests tab of register/login requests
var jsonData = pm.response.json();
if (jsonData.success && jsonData.data.access_token) {
    pm.environment.set("access_token", jsonData.data.access_token);
    pm.environment.set("refresh_token", jsonData.data.refresh_token);
}
```

## Expected Response Formats

### Success Response
```json
{
  "success": true,
  "data": { ... }
}
```

### Error Response
```json
{
  "success": false,
  "error": {
    "code": "ERROR_CODE",
    "message": "Error description"
  }
}
```

### Message Response
```json
{
  "success": true,
  "message": "Operation completed successfully"
}
```
