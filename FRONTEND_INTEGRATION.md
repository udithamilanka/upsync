# Frontend Integration Guide for Upsync API

Complete reference for building a frontend application that integrates with the Upsync REST API.

## Table of Contents
1. [API Overview](#api-overview)
2. [Authentication Flow](#authentication-flow)
3. [API Endpoints](#api-endpoints)
4. [Request/Response Examples](#requestresponse-examples)
5. [TypeScript Interfaces](#typescript-interfaces)
6. [Error Handling](#error-handling)
7. [Implementation Examples](#implementation-examples)

---

## API Overview

**Base URL:** `http://localhost:8080`

**Authentication:** JWT Bearer Token in Authorization header

**Response Format:** JSON

**CORS:** Not yet configured (needs to be added for frontend)

---

## Authentication Flow

### 1. Registration/Login Flow

```
User enters credentials
    ↓
POST /api/v1/auth/register or /api/v1/auth/login
    ↓
Receive: access_token (15 min) + refresh_token (7 days)
    ↓
Store tokens (localStorage/sessionStorage/memory)
    ↓
Use access_token for authenticated requests
```

### 2. Token Refresh Flow

```
Access token expires (15 min)
    ↓
POST /api/v1/auth/refresh with refresh_token
    ↓
Receive: new access_token + new refresh_token
    ↓
Update stored tokens
    ↓
Retry original request
```

### 3. Logout Flow

```
User clicks logout
    ↓
POST /api/v1/auth/logout with refresh_token
    ↓
Clear stored tokens
    ↓
Redirect to login
```

---

## API Endpoints

### Public Endpoints (No Authentication Required)

#### 1. Health Check
```
GET /health
```

#### 2. Register User
```
POST /api/v1/auth/register
Content-Type: application/json

Body:
{
  "email": "user@example.com",
  "password": "password123"
}
```

#### 3. Login User
```
POST /api/v1/auth/login
Content-Type: application/json

Body:
{
  "email": "user@example.com",
  "password": "password123"
}
```

#### 4. Refresh Token
```
POST /api/v1/auth/refresh
Content-Type: application/json

Body:
{
  "refresh_token": "uuid-string"
}
```

#### 5. Logout
```
POST /api/v1/auth/logout
Content-Type: application/json

Body:
{
  "refresh_token": "uuid-string"
}
```

### Protected Endpoints (Require Authentication)

#### 1. Get User Profile
```
GET /api/v1/users/me
Authorization: Bearer <access_token>
```

---

## Request/Response Examples

### Registration Success (201 Created)

**Request:**
```http
POST /api/v1/auth/register
Content-Type: application/json

{
  "email": "john@example.com",
  "password": "securepass123"
}
```

**Response:**
```json
{
  "success": true,
  "data": {
    "access_token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...",
    "refresh_token": "550e8400-e29b-41d4-a716-446655440000",
    "user": {
      "id": 1,
      "email": "john@example.com",
      "created_at": "2025-12-07T10:00:00Z",
      "updated_at": "2025-12-07T10:00:00Z"
    }
  }
}
```

### Login Success (200 OK)

**Request:**
```http
POST /api/v1/auth/login
Content-Type: application/json

{
  "email": "john@example.com",
  "password": "securepass123"
}
```

**Response:**
```json
{
  "success": true,
  "data": {
    "access_token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...",
    "refresh_token": "550e8400-e29b-41d4-a716-446655440000",
    "user": {
      "id": 1,
      "email": "john@example.com",
      "created_at": "2025-12-07T10:00:00Z",
      "updated_at": "2025-12-07T10:00:00Z"
    }
  }
}
```

### Get Profile Success (200 OK)

**Request:**
```http
GET /api/v1/users/me
Authorization: Bearer eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...
```

**Response:**
```json
{
  "success": true,
  "data": {
    "id": 1,
    "email": "john@example.com",
    "created_at": "2025-12-07T10:00:00Z",
    "updated_at": "2025-12-07T10:00:00Z"
  }
}
```

### Refresh Token Success (200 OK)

**Request:**
```http
POST /api/v1/auth/refresh
Content-Type: application/json

{
  "refresh_token": "550e8400-e29b-41d4-a716-446655440000"
}
```

**Response:**
```json
{
  "success": true,
  "data": {
    "access_token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...",
    "refresh_token": "a1b2c3d4-e5f6-7890-abcd-ef1234567890",
    "user": {
      "id": 1,
      "email": "john@example.com",
      "created_at": "2025-12-07T10:00:00Z",
      "updated_at": "2025-12-07T10:00:00Z"
    }
  }
}
```

### Logout Success (200 OK)

**Request:**
```http
POST /api/v1/auth/logout
Content-Type: application/json

{
  "refresh_token": "550e8400-e29b-41d4-a716-446655440000"
}
```

**Response:**
```json
{
  "success": true,
  "message": "Logged out successfully"
}
```

---

## TypeScript Interfaces

### Response Types

```typescript
// Base response structure
interface ApiResponse<T> {
  success: boolean;
  data?: T;
  error?: ApiError;
  message?: string;
}

// Error structure
interface ApiError {
  code: string;
  message: string;
}

// User object
interface User {
  id: number;
  email: string;
  created_at: string;
  updated_at: string;
}

// Auth response
interface AuthResponse {
  access_token: string;
  refresh_token: string;
  user: User;
}

// Register/Login request
interface AuthRequest {
  email: string;
  password: string;
}

// Refresh token request
interface RefreshTokenRequest {
  refresh_token: string;
}

// Logout request
interface LogoutRequest {
  refresh_token: string;
}
```

### Complete Type Definitions

```typescript
// API response types
type RegisterResponse = ApiResponse<AuthResponse>;
type LoginResponse = ApiResponse<AuthResponse>;
type RefreshResponse = ApiResponse<AuthResponse>;
type LogoutResponse = ApiResponse<never>;
type ProfileResponse = ApiResponse<User>;

// Error codes enum
enum ErrorCode {
  INVALID_CREDENTIALS = 'INVALID_CREDENTIALS',
  UNAUTHORIZED = 'UNAUTHORIZED',
  USER_EXISTS = 'USER_EXISTS',
  INVALID_TOKEN = 'INVALID_TOKEN',
  USER_NOT_FOUND = 'USER_NOT_FOUND',
  INVALID_INPUT = 'INVALID_INPUT',
  INTERNAL_SERVER_ERROR = 'INTERNAL_SERVER_ERROR',
  TOKEN_REVOKED = 'TOKEN_REVOKED',
  TOKEN_EXPIRED = 'TOKEN_EXPIRED',
}
```

---

## Error Handling

### Error Response Format

All errors follow this structure:

```json
{
  "success": false,
  "error": {
    "code": "ERROR_CODE",
    "message": "Human readable error message"
  }
}
```

### Error Codes and HTTP Status

| Error Code | HTTP Status | Description | When It Occurs |
|------------|-------------|-------------|----------------|
| `INVALID_CREDENTIALS` | 401 | Wrong email or password | Login with incorrect credentials |
| `UNAUTHORIZED` | 401 | Missing or invalid auth | No auth header or invalid format |
| `INVALID_TOKEN` | 401 | Invalid or expired token | Token is malformed or expired |
| `TOKEN_REVOKED` | 401 | Token has been revoked | Using a logged-out refresh token |
| `TOKEN_EXPIRED` | 401 | Token has expired | Refresh token expired (7 days) |
| `USER_EXISTS` | 409 | Email already registered | Registration with existing email |
| `USER_NOT_FOUND` | 404 | User doesn't exist | Invalid user lookup |
| `INVALID_INPUT` | 400 | Invalid request data | Bad email format, short password |
| `INTERNAL_SERVER_ERROR` | 500 | Server error | Unexpected server issues |

### Example Error Responses

**Invalid Credentials (401):**
```json
{
  "success": false,
  "error": {
    "code": "INVALID_CREDENTIALS",
    "message": "Invalid email or password"
  }
}
```

**User Already Exists (409):**
```json
{
  "success": false,
  "error": {
    "code": "USER_EXISTS",
    "message": "User with this email already exists"
  }
}
```

**Invalid Input (400):**
```json
{
  "success": false,
  "error": {
    "code": "INVALID_INPUT",
    "message": "Invalid input data"
  }
}
```

**Unauthorized (401):**
```json
{
  "success": false,
  "error": {
    "code": "UNAUTHORIZED",
    "message": "Authorization header required"
  }
}
```

---

## Implementation Examples

### JavaScript/Fetch API

```javascript
const API_BASE_URL = 'http://localhost:8080';

// Register user
async function register(email, password) {
  const response = await fetch(`${API_BASE_URL}/api/v1/auth/register`, {
    method: 'POST',
    headers: {
      'Content-Type': 'application/json',
    },
    body: JSON.stringify({ email, password }),
  });

  const data = await response.json();

  if (!data.success) {
    throw new Error(data.error.message);
  }

  // Store tokens
  localStorage.setItem('access_token', data.data.access_token);
  localStorage.setItem('refresh_token', data.data.refresh_token);

  return data.data;
}

// Login user
async function login(email, password) {
  const response = await fetch(`${API_BASE_URL}/api/v1/auth/login`, {
    method: 'POST',
    headers: {
      'Content-Type': 'application/json',
    },
    body: JSON.stringify({ email, password }),
  });

  const data = await response.json();

  if (!data.success) {
    throw new Error(data.error.message);
  }

  // Store tokens
  localStorage.setItem('access_token', data.data.access_token);
  localStorage.setItem('refresh_token', data.data.refresh_token);

  return data.data;
}

// Get user profile
async function getProfile() {
  const accessToken = localStorage.getItem('access_token');

  const response = await fetch(`${API_BASE_URL}/api/v1/users/me`, {
    headers: {
      'Authorization': `Bearer ${accessToken}`,
    },
  });

  const data = await response.json();

  if (!data.success) {
    // Try to refresh token if unauthorized
    if (data.error.code === 'INVALID_TOKEN') {
      await refreshToken();
      return getProfile(); // Retry
    }
    throw new Error(data.error.message);
  }

  return data.data;
}

// Refresh access token
async function refreshToken() {
  const refreshToken = localStorage.getItem('refresh_token');

  const response = await fetch(`${API_BASE_URL}/api/v1/auth/refresh`, {
    method: 'POST',
    headers: {
      'Content-Type': 'application/json',
    },
    body: JSON.stringify({ refresh_token: refreshToken }),
  });

  const data = await response.json();

  if (!data.success) {
    // If refresh fails, logout user
    logout();
    throw new Error('Session expired. Please login again.');
  }

  // Update tokens
  localStorage.setItem('access_token', data.data.access_token);
  localStorage.setItem('refresh_token', data.data.refresh_token);

  return data.data;
}

// Logout user
async function logout() {
  const refreshToken = localStorage.getItem('refresh_token');

  if (refreshToken) {
    await fetch(`${API_BASE_URL}/api/v1/auth/logout`, {
      method: 'POST',
      headers: {
        'Content-Type': 'application/json',
      },
      body: JSON.stringify({ refresh_token: refreshToken }),
    });
  }

  // Clear tokens
  localStorage.removeItem('access_token');
  localStorage.removeItem('refresh_token');
}
```

### React Example (with Axios)

```typescript
// api.ts
import axios from 'axios';

const API_BASE_URL = 'http://localhost:8080';

const api = axios.create({
  baseURL: API_BASE_URL,
  headers: {
    'Content-Type': 'application/json',
  },
});

// Request interceptor to add auth token
api.interceptors.request.use(
  (config) => {
    const token = localStorage.getItem('access_token');
    if (token) {
      config.headers.Authorization = `Bearer ${token}`;
    }
    return config;
  },
  (error) => Promise.reject(error)
);

// Response interceptor to handle token refresh
api.interceptors.response.use(
  (response) => response,
  async (error) => {
    const originalRequest = error.config;

    // If 401 and not already retried
    if (error.response?.status === 401 && !originalRequest._retry) {
      originalRequest._retry = true;

      try {
        const refreshToken = localStorage.getItem('refresh_token');
        const response = await axios.post(`${API_BASE_URL}/api/v1/auth/refresh`, {
          refresh_token: refreshToken,
        });

        const { access_token, refresh_token } = response.data.data;
        localStorage.setItem('access_token', access_token);
        localStorage.setItem('refresh_token', refresh_token);

        // Retry original request with new token
        originalRequest.headers.Authorization = `Bearer ${access_token}`;
        return api(originalRequest);
      } catch (refreshError) {
        // Refresh failed, logout user
        localStorage.removeItem('access_token');
        localStorage.removeItem('refresh_token');
        window.location.href = '/login';
        return Promise.reject(refreshError);
      }
    }

    return Promise.reject(error);
  }
);

export default api;
```

```typescript
// authService.ts
import api from './api';

export const authService = {
  async register(email: string, password: string) {
    const response = await api.post('/api/v1/auth/register', { email, password });
    const { access_token, refresh_token, user } = response.data.data;

    localStorage.setItem('access_token', access_token);
    localStorage.setItem('refresh_token', refresh_token);

    return user;
  },

  async login(email: string, password: string) {
    const response = await api.post('/api/v1/auth/login', { email, password });
    const { access_token, refresh_token, user } = response.data.data;

    localStorage.setItem('access_token', access_token);
    localStorage.setItem('refresh_token', refresh_token);

    return user;
  },

  async logout() {
    const refreshToken = localStorage.getItem('refresh_token');
    if (refreshToken) {
      await api.post('/api/v1/auth/logout', { refresh_token: refreshToken });
    }

    localStorage.removeItem('access_token');
    localStorage.removeItem('refresh_token');
  },

  async getProfile() {
    const response = await api.get('/api/v1/users/me');
    return response.data.data;
  },

  isAuthenticated() {
    return !!localStorage.getItem('access_token');
  },
};
```

### Vue.js Example (Composable)

```typescript
// useAuth.ts
import { ref, computed } from 'vue';
import api from './api';

const user = ref<User | null>(null);
const loading = ref(false);
const error = ref<string | null>(null);

export function useAuth() {
  const isAuthenticated = computed(() => !!user.value);

  async function register(email: string, password: string) {
    loading.value = true;
    error.value = null;

    try {
      const response = await api.post('/api/v1/auth/register', { email, password });
      const { access_token, refresh_token, user: userData } = response.data.data;

      localStorage.setItem('access_token', access_token);
      localStorage.setItem('refresh_token', refresh_token);
      user.value = userData;

      return userData;
    } catch (err: any) {
      error.value = err.response?.data?.error?.message || 'Registration failed';
      throw err;
    } finally {
      loading.value = false;
    }
  }

  async function login(email: string, password: string) {
    loading.value = true;
    error.value = null;

    try {
      const response = await api.post('/api/v1/auth/login', { email, password });
      const { access_token, refresh_token, user: userData } = response.data.data;

      localStorage.setItem('access_token', access_token);
      localStorage.setItem('refresh_token', refresh_token);
      user.value = userData;

      return userData;
    } catch (err: any) {
      error.value = err.response?.data?.error?.message || 'Login failed';
      throw err;
    } finally {
      loading.value = false;
    }
  }

  async function logout() {
    loading.value = true;

    try {
      const refreshToken = localStorage.getItem('refresh_token');
      if (refreshToken) {
        await api.post('/api/v1/auth/logout', { refresh_token: refreshToken });
      }
    } finally {
      localStorage.removeItem('access_token');
      localStorage.removeItem('refresh_token');
      user.value = null;
      loading.value = false;
    }
  }

  async function fetchProfile() {
    loading.value = true;

    try {
      const response = await api.get('/api/v1/users/me');
      user.value = response.data.data;
      return user.value;
    } catch (err: any) {
      error.value = err.response?.data?.error?.message || 'Failed to fetch profile';
      throw err;
    } finally {
      loading.value = false;
    }
  }

  return {
    user,
    loading,
    error,
    isAuthenticated,
    register,
    login,
    logout,
    fetchProfile,
  };
}
```

---

## Important Considerations for Frontend

### 1. CORS Configuration Needed

The backend currently doesn't have CORS configured. You'll need to add CORS middleware to allow frontend requests.

**Backend needs to add:**
```go
// In cmd/api/main.go, add CORS middleware
import "github.com/gin-contrib/cors"

router.Use(cors.New(cors.Config{
    AllowOrigins:     []string{"http://localhost:3000", "http://localhost:5173"},
    AllowMethods:     []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
    AllowHeaders:     []string{"Origin", "Content-Type", "Authorization"},
    AllowCredentials: true,
}))
```

### 2. Token Storage

**Options:**
- `localStorage` - Persists across browser sessions (simple but XSS vulnerable)
- `sessionStorage` - Cleared when tab closes
- `httpOnly cookies` - Most secure (requires backend changes)
- Memory only - Most secure but lost on refresh

**Recommendation:** Store refresh_token in httpOnly cookie, access_token in memory

### 3. Auto Token Refresh

Implement automatic token refresh before expiration:

```javascript
// Refresh token 1 minute before expiry
const REFRESH_BEFORE_EXPIRY = 60000; // 1 minute
const ACCESS_TOKEN_DURATION = 15 * 60 * 1000; // 15 minutes

setTimeout(() => {
  refreshToken();
}, ACCESS_TOKEN_DURATION - REFRESH_BEFORE_EXPIRY);
```

### 4. Protected Routes

Implement route guards to protect authenticated pages:

**React Router:**
```typescript
function PrivateRoute({ children }) {
  const { isAuthenticated } = useAuth();
  return isAuthenticated ? children : <Navigate to="/login" />;
}
```

**Vue Router:**
```typescript
router.beforeEach((to, from, next) => {
  const requiresAuth = to.matched.some(record => record.meta.requiresAuth);
  const isAuthenticated = !!localStorage.getItem('access_token');

  if (requiresAuth && !isAuthenticated) {
    next('/login');
  } else {
    next();
  }
});
```

### 5. Form Validation

Match the backend validation:
- Email: Must be valid email format
- Password: Minimum 8 characters

---

## Quick Start Checklist

- [ ] Set up CORS on backend
- [ ] Create API service/client
- [ ] Implement authentication flow (register, login, logout)
- [ ] Implement token refresh logic
- [ ] Set up protected routes
- [ ] Handle error states
- [ ] Add loading states
- [ ] Store tokens securely
- [ ] Test all endpoints

---

## Example Pages Needed

1. **Login Page** - Email/password form → POST /api/v1/auth/login
2. **Register Page** - Email/password form → POST /api/v1/auth/register
3. **Dashboard/Profile Page** - Protected, shows user info → GET /api/v1/users/me
4. **Logout** - Button that calls logout endpoint and clears tokens

---

## Testing the Integration

1. Start the backend: `go run cmd/api/main.go`
2. Start your frontend dev server
3. Test registration flow
4. Test login flow
5. Test protected route access
6. Test token refresh (wait 15 min or modify token duration)
7. Test logout flow
8. Test error handling (wrong password, invalid email, etc.)

---

## Need Help?

Refer to:
- `README.md` - Backend overview
- `POSTMAN_GUIDE.md` - Detailed API testing guide
- `API_TESTING.md` - Quick API reference

Backend runs on: `http://localhost:8080`
Frontend should run on: `http://localhost:3000` (React) or `http://localhost:5173` (Vite)
