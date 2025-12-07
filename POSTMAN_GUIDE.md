# Postman Testing Guide for Upsync API

Complete guide for testing the Upsync API using Postman.

## Table of Contents
1. [Initial Setup](#initial-setup)
2. [Environment Variables](#environment-variables)
3. [API Endpoints](#api-endpoints)
4. [Auto-Save Tokens](#auto-save-tokens)
5. [Test Scripts](#test-scripts)
6. [Complete Test Flow](#complete-test-flow)

---

## Initial Setup

### 1. Create a New Collection
1. Open Postman
2. Click **Collections** in the left sidebar
3. Click **New Collection**
4. Name it: `Upsync API`
5. Click **Create**

### 2. Set Base URL
1. Click on your collection
2. Go to **Variables** tab
3. Add a variable:
   - Variable: `base_url`
   - Initial Value: `http://localhost:8080`
   - Current Value: `http://localhost:8080`
4. Click **Save**

---

## Environment Variables

### Create Environment

1. Click the **Environments** icon (eye icon) in top right
2. Click **Create Environment**
3. Name it: `Upsync Local`
4. Add these variables:

| Variable | Initial Value | Current Value |
|----------|--------------|---------------|
| `base_url` | `http://localhost:8080` | `http://localhost:8080` |
| `access_token` | (leave empty) | (leave empty) |
| `refresh_token` | (leave empty) | (leave empty) |
| `user_email` | `test@example.com` | `test@example.com` |
| `user_password` | `password123` | `password123` |

5. Click **Save**
6. Select this environment from the dropdown in top right

---

## API Endpoints

### 1. Health Check

**Request:**
- Method: `GET`
- URL: `{{base_url}}/health`

**Expected Response:**
```json
{
  "status": "healthy"
}
```

---

### 2. Register User

**Request:**
- Method: `POST`
- URL: `{{base_url}}/api/v1/auth/register`
- Headers:
  - `Content-Type`: `application/json`
- Body (raw JSON):
```json
{
  "email": "{{user_email}}",
  "password": "{{user_password}}"
}
```

**Expected Response (201 Created):**
```json
{
  "success": true,
  "data": {
    "access_token": "eyJhbGciOiJIUzI1NiIs...",
    "refresh_token": "550e8400-e29b-41d4-a716-446655440000",
    "user": {
      "id": 1,
      "email": "test@example.com",
      "created_at": "2025-12-07T10:00:00Z",
      "updated_at": "2025-12-07T10:00:00Z"
    }
  }
}
```

**Test Script (Auto-save tokens):**
Go to the **Tests** tab and add:
```javascript
if (pm.response.code === 201) {
    var jsonData = pm.response.json();
    if (jsonData.success && jsonData.data.access_token) {
        pm.environment.set("access_token", jsonData.data.access_token);
        pm.environment.set("refresh_token", jsonData.data.refresh_token);
        console.log("Tokens saved successfully!");
    }
}
```

---

### 3. Login User

**Request:**
- Method: `POST`
- URL: `{{base_url}}/api/v1/auth/login`
- Headers:
  - `Content-Type`: `application/json`
- Body (raw JSON):
```json
{
  "email": "{{user_email}}",
  "password": "{{user_password}}"
}
```

**Expected Response (200 OK):**
```json
{
  "success": true,
  "data": {
    "access_token": "eyJhbGciOiJIUzI1NiIs...",
    "refresh_token": "550e8400-e29b-41d4-a716-446655440000",
    "user": {
      "id": 1,
      "email": "test@example.com",
      "created_at": "2025-12-07T10:00:00Z",
      "updated_at": "2025-12-07T10:00:00Z"
    }
  }
}
```

**Test Script (Auto-save tokens):**
```javascript
if (pm.response.code === 200) {
    var jsonData = pm.response.json();
    if (jsonData.success && jsonData.data.access_token) {
        pm.environment.set("access_token", jsonData.data.access_token);
        pm.environment.set("refresh_token", jsonData.data.refresh_token);
        console.log("Tokens saved successfully!");
    }
}
```

---

### 4. Get User Profile (Protected)

**Request:**
- Method: `GET`
- URL: `{{base_url}}/api/v1/users/me`
- Headers:
  - `Authorization`: `Bearer {{access_token}}`

**Expected Response (200 OK):**
```json
{
  "success": true,
  "data": {
    "id": 1,
    "email": "test@example.com",
    "created_at": "2025-12-07T10:00:00Z",
    "updated_at": "2025-12-07T10:00:00Z"
  }
}
```

**Note:** This endpoint requires authentication. Make sure you've run Register or Login first to get the access token.

---

### 5. Refresh Access Token

**Request:**
- Method: `POST`
- URL: `{{base_url}}/api/v1/auth/refresh`
- Headers:
  - `Content-Type`: `application/json`
- Body (raw JSON):
```json
{
  "refresh_token": "{{refresh_token}}"
}
```

**Expected Response (200 OK):**
```json
{
  "success": true,
  "data": {
    "access_token": "eyJhbGciOiJIUzI1NiIs...",
    "refresh_token": "another-uuid-here",
    "user": {
      "id": 1,
      "email": "test@example.com",
      "created_at": "2025-12-07T10:00:00Z",
      "updated_at": "2025-12-07T10:00:00Z"
    }
  }
}
```

**Test Script (Auto-save new tokens):**
```javascript
if (pm.response.code === 200) {
    var jsonData = pm.response.json();
    if (jsonData.success && jsonData.data.access_token) {
        pm.environment.set("access_token", jsonData.data.access_token);
        pm.environment.set("refresh_token", jsonData.data.refresh_token);
        console.log("New tokens saved successfully!");
    }
}
```

---

### 6. Logout

**Request:**
- Method: `POST`
- URL: `{{base_url}}/api/v1/auth/logout`
- Headers:
  - `Content-Type`: `application/json`
- Body (raw JSON):
```json
{
  "refresh_token": "{{refresh_token}}"
}
```

**Expected Response (200 OK):**
```json
{
  "success": true,
  "message": "Logged out successfully"
}
```

**Test Script (Clear tokens):**
```javascript
if (pm.response.code === 200) {
    pm.environment.unset("access_token");
    pm.environment.unset("refresh_token");
    console.log("Tokens cleared successfully!");
}
```

---

## Auto-Save Tokens

To automatically save tokens after login/register, add this script to the **Tests** tab of those requests:

```javascript
// For Register and Login endpoints
if (pm.response.code === 200 || pm.response.code === 201) {
    var jsonData = pm.response.json();
    if (jsonData.success && jsonData.data) {
        // Save access token
        if (jsonData.data.access_token) {
            pm.environment.set("access_token", jsonData.data.access_token);
            console.log("✓ Access token saved");
        }

        // Save refresh token
        if (jsonData.data.refresh_token) {
            pm.environment.set("refresh_token", jsonData.data.refresh_token);
            console.log("✓ Refresh token saved");
        }

        // Save user info
        if (jsonData.data.user) {
            pm.environment.set("user_id", jsonData.data.user.id);
            console.log("✓ User ID saved:", jsonData.data.user.id);
        }
    }
}

// Test assertions
pm.test("Status code is successful", function () {
    pm.expect(pm.response.code).to.be.oneOf([200, 201]);
});

pm.test("Response has success field", function () {
    var jsonData = pm.response.json();
    pm.expect(jsonData.success).to.eql(true);
});

pm.test("Response contains access token", function () {
    var jsonData = pm.response.json();
    pm.expect(jsonData.data.access_token).to.be.a('string');
});
```

---

## Test Scripts

### Generic Test Script for All Endpoints

Add these tests to verify responses:

```javascript
// Check response time
pm.test("Response time is less than 500ms", function () {
    pm.expect(pm.response.responseTime).to.be.below(500);
});

// Check status code
pm.test("Status code is successful", function () {
    pm.response.to.have.status(200);
});

// Check content type
pm.test("Content-Type is JSON", function () {
    pm.expect(pm.response.headers.get("Content-Type")).to.include("application/json");
});

// Check response structure
pm.test("Response has success field", function () {
    var jsonData = pm.response.json();
    pm.expect(jsonData).to.have.property('success');
});
```

### Test Script for Protected Endpoints

```javascript
// Verify authentication
pm.test("Request has Authorization header", function () {
    pm.expect(pm.request.headers.get("Authorization")).to.include("Bearer");
});

pm.test("Authentication successful", function () {
    pm.response.to.not.have.status(401);
});

pm.test("Response contains user data", function () {
    var jsonData = pm.response.json();
    pm.expect(jsonData.data).to.have.property('id');
    pm.expect(jsonData.data).to.have.property('email');
});
```

---

## Complete Test Flow

### Step-by-Step Testing Sequence

1. **Test 1: Health Check**
   - Verify API is running
   - Should return `{"status": "healthy"}`

2. **Test 2: Register New User**
   - Create a new account
   - Tokens will be auto-saved to environment
   - Note: Use a unique email each time or delete user from database

3. **Test 3: Get Profile**
   - Test the protected endpoint
   - Uses the access token from registration

4. **Test 4: Logout**
   - Revokes the refresh token
   - Tokens will be cleared from environment

5. **Test 5: Login**
   - Login with the same credentials
   - New tokens will be saved

6. **Test 6: Refresh Token**
   - Get a new access token using refresh token
   - Old refresh token is invalidated
   - New tokens are saved

7. **Test 7: Get Profile Again**
   - Verify new access token works

---

## Error Testing

### Test Invalid Credentials

**Login with Wrong Password:**
```json
{
  "email": "test@example.com",
  "password": "wrongpassword"
}
```

**Expected Response (401 Unauthorized):**
```json
{
  "success": false,
  "error": {
    "code": "INVALID_CREDENTIALS",
    "message": "Invalid email or password"
  }
}
```

### Test Missing Authorization

**Get Profile without Token:**
- Remove the Authorization header
- Expected Response (401):
```json
{
  "success": false,
  "error": {
    "code": "UNAUTHORIZED",
    "message": "Authorization header required"
  }
}
```

### Test Invalid Token

**Use Invalid Token:**
- Set Authorization to `Bearer invalid-token-here`
- Expected Response (401):
```json
{
  "success": false,
  "error": {
    "code": "INVALID_TOKEN",
    "message": "Invalid or expired token"
  }
}
```

### Test Duplicate Email

**Register with Existing Email:**
```json
{
  "email": "test@example.com",
  "password": "password123"
}
```

**Expected Response (409 Conflict):**
```json
{
  "success": false,
  "error": {
    "code": "USER_EXISTS",
    "message": "User with this email already exists"
  }
}
```

### Test Validation Errors

**Invalid Email Format:**
```json
{
  "email": "not-an-email",
  "password": "password123"
}
```

**Password Too Short:**
```json
{
  "email": "test@example.com",
  "password": "short"
}
```

**Expected Response (400 Bad Request):**
```json
{
  "success": false,
  "error": {
    "code": "INVALID_INPUT",
    "message": "Invalid input data"
  }
}
```

---

## Collection Runner

To run all tests automatically:

1. Click on your collection name
2. Click **Run** button
3. Select all requests
4. Set iterations to 1
5. Click **Run Upsync API**

This will execute all requests in sequence and show you the results.

---

## Pre-request Scripts

### Global Pre-request Script

Add this to your **Collection** settings → **Pre-request Scripts**:

```javascript
// Log request details
console.log("=================================");
console.log("Request:", pm.request.method, pm.request.url.toString());
console.log("Time:", new Date().toISOString());

// Check if access token exists for protected routes
if (pm.request.url.toString().includes("/users/")) {
    var token = pm.environment.get("access_token");
    if (!token) {
        console.warn("⚠ Warning: No access token found. Please login first.");
    }
}
```

---

## Tips & Best Practices

1. **Use Environment Variables**: Always use `{{variable}}` syntax instead of hardcoding values

2. **Save Tokens Automatically**: Add test scripts to save tokens after authentication

3. **Organize Folders**: Create folders in your collection:
   - Auth (register, login, refresh, logout)
   - Users (get profile, update profile)
   - Health (health check)

4. **Use Meaningful Names**: Name your requests clearly (e.g., "Register New User" instead of "POST /register")

5. **Add Descriptions**: Document each request with expected inputs and outputs

6. **Create Multiple Environments**:
   - `Upsync Local` (http://localhost:8080)
   - `Upsync Staging` (your staging URL)
   - `Upsync Production` (your production URL)

7. **Export Collection**: Save your collection as JSON and commit to git (without environment variables)

8. **Monitor Response Times**: Keep an eye on the response time shown in Postman

9. **Check Console**: Use Postman Console (View → Show Postman Console) to see detailed logs

10. **Version Control**: Export and backup your collection regularly

---

## Troubleshooting

### "Authorization header required"
- Make sure you've added the Authorization header
- Format: `Bearer {{access_token}}`
- Verify the access token is saved in environment variables

### "Invalid or expired token"
- Access tokens expire after 15 minutes
- Use the Refresh Token endpoint to get a new one
- Or login again

### "User with this email already exists"
- Email is already registered
- Use a different email or delete the user from the database
- Or just use the Login endpoint instead

### "Invalid input data"
- Check email format (must be valid email)
- Check password length (minimum 8 characters)
- Ensure JSON is properly formatted

### Cannot connect to server
- Verify the API is running: `go run cmd/api/main.go`
- Check the base_url is correct: `http://localhost:8080`
- Ensure PostgreSQL is running

---

## Sample Postman Collection Export

You can create a collection with all these requests. Here's what the structure should look like:

```
Upsync API/
├── Health/
│   └── Health Check
├── Auth/
│   ├── Register User
│   ├── Login User
│   ├── Refresh Token
│   └── Logout
├── Users/
│   └── Get My Profile
└── Error Tests/
    ├── Invalid Credentials
    ├── Missing Authorization
    ├── Invalid Token
    ├── Duplicate Email
    └── Validation Errors
```

---

## Quick Reference

| Endpoint | Method | Auth Required | Description |
|----------|--------|---------------|-------------|
| `/health` | GET | No | Health check |
| `/api/v1/auth/register` | POST | No | Register new user |
| `/api/v1/auth/login` | POST | No | Login user |
| `/api/v1/auth/refresh` | POST | No | Refresh access token |
| `/api/v1/auth/logout` | POST | No | Logout user |
| `/api/v1/users/me` | GET | Yes | Get user profile |

---

## Need Help?

- Check server logs for detailed error messages
- Use Postman Console to see request/response details
- Verify database migrations are run
- Ensure `.env` file is configured correctly
- Check that PostgreSQL is running and accessible
