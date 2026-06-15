# BizPaperTrail API Documentation

This document outlines all the available endpoints for the BizPaperTrail backend, their expected parameters, data models, response shapes, and how to interact with them. It is designed to provide comprehensive context for a frontend generator like Lovable to develop a proper website.

---

## Base URL & Configuration

All main API requests should be prefixed with `/api`.
For local development, the base URL is `http://localhost:3400/api`.

**CORS Configuration:**
Currently, the backend allows CORS requests from `http://localhost:3000`. Ensure the frontend runs on this port or updates the backend CORS policy if another domain is used.

---

## Standard Response Structure

The backend uniformly wraps **all** responses (both success and error) in the following JSON structure:

```json
{
  "status_code": 200,
  "data": { ... },     // Payload (usually an object, array, or null)
  "meta": { ... },     // Metadata (used for tokens, pagination info, etc., or null)
  "message": "Operation Successful",
  "error": null        // Detailed error information on failure, otherwise null
}
```

*Frontend logic should always unwrap `data` or `meta` from this wrapper structure.*

---

## Data Models

When the API returns `data`, it frequently returns these standard objects:

#### User Object

```json
{
  "id": "uuid-string",
  "email": "user@example.com",
  "phone_number": "+1234567890",
  "business_name": "BUSINESS NAME",
  "is_admin": false,
  "verified": true,
  "blacklisted": false,
  "created_at": "2026-06-15T18:00:00Z",
  "updated_at": "2026-06-15T18:00:00Z"
}
```

#### Policy Object

```json
{
  "id": "uuid-string",
  "title": "Refund Policy",
  "description": "Details here...",
  "category": "Refunds",
  "created_at": "2026-06-15T18:00:00Z",
  "updated_at": "2026-06-15T18:00:00Z"
}
```

---

## 1. System Endpoints

### Health Check

**Route:** `GET /healthz`
**Description:** Health check to ensure the server is running.
*Note: This is an unauthenticated root-level route, NOT under `/api`.*

---

## 2. Public Endpoints (Account)

These endpoints do not require authentication and are grouped under `/api/account`.

### Register User

**Route:** `POST /api/account/register`
**Description:** Creates a new business owner profile. An OTP is automatically sent to the provided email.
**Request Body:**

```json
{
  "name": "John Doe",
  "email": "john@example.com",
  "password": "strongPassword123",
  "business_name": "Doe Enterprises",
  "phone_number": "+1234567890"
}
```

**Response Data:** Returns the created `User Object`.

### Verify User Token

**Route:** `PUT /api/account/verify`
**Description:** Verifies an OTP token sent to the user's email. This is used for Email Verification, Login (2FA), and Password Resets.
**Request Body:**

```json
{
  "email": "john@example.com",
  "token": "123456",
  "verification_type": "Email" 
}
```

*`verification_type` options:* `"Email"`, `"Login"`, or `"resetpassword"`.

**Response Behavior by Type:**

- `"Email"` or `"Login"`: `data` contains the `User Object`. `meta` contains the JWTs:

  ```json
  "meta": {
    "access_token": "ey...",
    "refresh_token": "ey..."
  }
  ```

- `"resetpassword"`: `data` is null. `meta` contains an authorized reset token:

  ```json
  "meta": {
    "reset_token": "abc123xyz..."
  }
  ```

### Login

**Route:** `POST /api/account/login`
**Description:** Validates user credentials. If correct, an OTP is generated and sent to the email for 2FA.
**Request Body:**

```json
{
  "email": "john@example.com",
  "password": "strongPassword123"
}
```

**Response Data:** `null`.
*Note: After a success response here, the frontend must prompt the user for the OTP, and then call the `PUT /api/account/verify` endpoint with `verification_type: "Login"` to actually get the JWTs.*

### Request Verification Token

**Route:** `POST /api/account/verification_token`
**Description:** Re-requests a verification OTP token for email verification or password reset.
**Request Body:**

```json
{
  "email": "john@example.com",
  "verification_type": "resetpassword"
}
```

*`verification_type` options:* `"Email"` or `"resetpassword"`.

### Reset Password

**Route:** `POST /api/account/reset_password`
**Description:** Resets the user's password using the authorized reset token obtained from the verify endpoint.
**Request Body:**

```json
{
  "email": "john@example.com",
  "reset_token": "token-from-verify-endpoint",
  "new_password": "newStrongPassword123",
  "confirm_password": "newStrongPassword123"
}
```

### Get All Policies

**Route:** `GET /api/account/policies`
**Description:** Retrieves an array of all global policies available in the system.
**Response Data:** Array of `Policy Objects`.

### Get Policy By ID

**Route:** `GET /api/account/policy/:id`
**Description:** Retrieves details of a specific global policy by its UUID.
**Response Data:** A single `Policy Object`.

---

## 3. Protected Endpoints

All routes below require a valid JWT Access Token passed in the `Authorization` header:
`Authorization: Bearer <access_token>`

### Auth Group (`/api/auth`)

#### Refresh JWT Token

**Route:** `POST /api/auth/refresh`
**Description:** Exchanges a valid refresh token for a new set of access and refresh tokens.
**Request Body:**

```json
{
  "refresh_token": "your-refresh-token-string"
}
```

**Response Data:** `null`. `meta` contains the new tokens:

```json
"meta": {
  "access_token": "ey...",
  "refresh_token": "ey..."
}
```

#### Logout

**Route:** `POST /api/auth/logout`
**Description:** Logs the user out by blacklisting the current access token.
**Request Body:** None.

---

### User Group (`/api/user`)

#### Get User Details

**Route:** `GET /api/user/:id`
**Description:** Fetches profile information of a user by UUID.
**Response Data:** A `User Object`.

#### Add User Policies

**Route:** `POST /api/user/policies/:id`
**Description:** Associates one or multiple system policies to the authenticated user's account so they appear on their generated invoices.
**Request Body:**

```json
{
  "user_policies": [
    "123e4567-e89b-12d3-a456-426614174000",
    "987e6543-e21b-12d3-a456-426614174000"
  ]
}
```

*Note: The user ID is implicitly extracted from the JWT token. The `:id` in the URL path is currently ignored by the backend handler logic but MUST be provided to match the configured route (e.g., passing any placeholder like `0` or repeating the user id works).*

#### Get User Policies

**Route:** `GET /api/user/policies/:id`
**Description:** Retrieves the policies currently associated with the logged-in user.
**Response Data:** Array of `Policy Objects` representing the user's selected terms.
*Note: As above, the actual target user is derived from the JWT.*

#### Remove User Policy

**Route:** `PUT /api/user/policies/:id`
**Description:** Disassociates a specific policy from the authenticated user.
**Path Parameter:** The `:id` MUST be the **`policy_id`** that the user wants to remove (unlike the above user routes).

---

### Admin Group (`/api/admin`)

*These routes additionally require the authenticated user to have `is_admin: true` in their JWT payload.*

#### Register Admin

**Route:** `POST /api/admin`
**Description:** Creates a new administrator account.
**Request Body:** Same as `POST /api/account/register`.
**Response Data:** Returns the created `User Object` (with `is_admin: true`).

#### Add Global Policies

**Route:** `POST /api/admin/policies`
**Description:** Creates one or multiple new global terms/policies for users to pick from.
**Request Body:**

```json
{
  "policies": [
    {
      "title": "Refund Policy",
      "description": "All sales are final unless otherwise stated in the agreement.",
      "category": "Refunds"
    },
    {
      "title": "Payment Terms",
      "description": "Payments are due within 30 days.",
      "category": "Payments"
    }
  ]
}
```

#### Update Policy

**Route:** `PUT /api/admin/policy/:id`
**Description:** Updates an existing global policy.
**Request Body:**

```json
{
  "title": "Updated Refund Policy",
  "description": "Refunds are allowed within 7 days.",
  "category": "Refunds"
}
```

**Path Parameter:** `:id` is the UUID of the policy to update.

#### Delete Policy

**Route:** `DELETE /api/admin/policy/:id`
**Description:** Permanently deletes a global policy by its UUID.
