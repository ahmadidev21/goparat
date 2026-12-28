# Goparat – Project Progress & Technical Documentation

**Last updated:** 2026-12-28  
**Framework:** Laravel Go v0.5.0  
**Language:** Go 1.27.5  
**Database:** PostgreSQL  
**Development environment:** Windows  
**Repository:** https://github.com/ahmadidev21/goparat

---

## 1. Project Overview

Goparat is the Go implementation of the existing Laravel 8 Aparat backend.

The objective is to rebuild the backend using the official Laravel Go framework while preserving the existing business logic and API behavior as much as possible.

The project follows Laravel Go's official architecture and conventions. It does not use Gin or GORM.

### Main objectives

- Rebuild the existing Laravel 8 backend in Go.
- Preserve API compatibility where practical.
- Use Laravel Go's native components and architecture.
- Implement authentication and authorization.
- Implement registration and account verification.
- Use background jobs for asynchronous operations.
- Implement email delivery through Gmail SMTP.
- Prepare the foundation for future features such as refresh tokens, notifications, media processing, and other application services.

---

## 2. Technology Stack

| Component | Technology |
|---|---|
| Programming language | Go 1.27.5 |
| Backend framework | Laravel Go v0.5.0 |
| Database | PostgreSQL |
| ORM / Database access | Laravel Go Model and DB |
| Authentication | Laravel Go Auth |
| Token format | JWT |
| JWT library | `github.com/golang-jwt/jwt/v5` |
| Password hashing | Laravel Go Hash |
| Validation | Laravel Go Validation |
| Background jobs | Laravel Go Queue |
| Email | Laravel Go Mail |
| SMTP transport | Custom Gmail SMTP mailer |
| API testing | Postman |
| Automated testing | Go testing + Laravel Go testing utilities |

---

## 3. Application Architecture

The project follows a layered structure.

```text
HTTP Request
     |
     v
Routes
     |
     v
Middleware
     |
     v
Handlers
     |
     +------------------+
     |                  |
     v                  v
Validation          Services
     |                  |
     v                  v
Models / Database   Business Logic
     |
     v
PostgreSQL

Background Operations:
Handlers
    |
    v
Queue / Mail
    |
    v
Jobs / Mailers
    |
    v
External Services or Storage
```

### Responsibilities

**Routes**

Define API endpoints and connect them to handlers.

**Handlers**

Receive HTTP requests, validate input, coordinate application logic, and generate responses.

**Validation**

Defines request structures and validation rules.

**Models**

Represent database entities and implement framework authentication contracts.

**Services**

Contain reusable application-level functionality, including JWT generation and configuration.

**Middleware**

Handles cross-cutting concerns such as authentication and authorization.

**Jobs**

Perform background operations.

**Mailers**

Implement email transport.

**Mails**

Define the content of outgoing email messages.

---

## 4. Current Project Structure

The main implemented directories and files are:

```text
goparat/
│
├── bootstrap/
│   └── app.go
│
├── routes/
│   ├── api.go
│   └── web.go
│
├── handlers/
│   ├── auth/
│   │   ├── login.go
│   │   ├── login_validation.go
│   │   ├── me.go
│   │   └── token.go
│   │
│   └── registrations/
│       ├── register.go
│       ├── validation.go
│       ├── helpers.go
│       ├── delivery.go
│       ├── verify_registration.go
│       ├── resend_verification_code.go
│       ├── resend_verification_code_validation.go
│       └── register_test.go
│
├── middleware/
│   └── admin.go
│
├── models/
│   ├── user.go
│   └── userprovider.go
│
├── services/
│   ├── services.go
│   ├── jwt.go
│   └── services_test.go
│
├── jobs/
│   ├── jobs.go
│   ├── queue_probe.go
│   └── write_sms_mock.go
│
├── mails/
│   └── verification_code.go
│
├── mailers/
│   └── gmail.go
│
├── commands/
│   ├── commands.go
│   ├── probe_queue.go
│   └── mail_probe.go
│
├── database/
│   ├── migrations/
│   │   └── 0001_01_01_000000_create_users_table.go
│   ├── factories/
│   ├── seeders/
│   └── schema/
│
├── tests/
│   ├── feature/
│   │   ├── api_test.go
│   │   ├── admin_test.go
│   │   ├── registration_test.go
│   │   └── welcome_test.go
│   └── ...
│
└── doc/
```

The tree above focuses on the main areas implemented so far. It is not intended to list every framework-generated file.

---

# 5. Database and User Model

## 5.1 Users Table

The existing users table is preserved as the foundation of the authentication system.

Migration:

`database/migrations/0001_01_01_000000_create_users_table.go`

Current fields:

| Column | Purpose |
|---|---|
| id | Primary key |
| mobile | User mobile number |
| email | User email |
| name | User name |
| password | Hashed password |
| type | User role, default `user` |
| avatar | User avatar |
| website | User website |
| verify_code | Hashed verification code |
| verification_expires_at | Verification code expiration |
| verified_at | Account verification timestamp |
| created_at | Creation timestamp |
| updated_at | Update timestamp |
| deleted_at | Soft-delete timestamp |

Important decisions:

- Email and mobile are nullable.
- Both email and mobile are unique.
- At least one registration identifier is required.
- The verification code is stored as a hash.
- Raw OTP values are never stored in the database.
- Verification-related fields are cleared after successful verification.
- No separate verification table was introduced.
- The existing users table structure was retained.

## 5.2 User Model

File:

`models/user.go`

The User model implements Laravel Go's `auth.Authenticatable` contract.

Important methods:

- `AuthIdentifier()`
- `AuthPassword()`
- `AuthRememberToken()`
- `CurrentUser(ctx)`

Sensitive fields are excluded from JSON serialization:

- Password
- VerifyCode
- VerificationExpiresAt
- DeletedAt

This prevents internal authentication data from being exposed in API responses.

## 5.3 Custom User Provider

File:

`models/userprovider.go`

The default model user provider was extended to support login using either email or mobile.

The provider embeds:

```go
auth.ModelUsers[User]
```

It overrides:

```go
FindForLogin(ctx, login)
```

Behavior:

- If the identifier contains `@`, search by email.
- Otherwise, search by mobile.
- Email is normalized to lowercase.
- Mobile must already be normalized.
- A missing user returns `nil` rather than exposing a database not-found error as an authentication result.

The provider is registered in:

`bootstrap/app.go`

```go
Users: []laravel.UserProvider{
    laravel.Users[models.User](models.UserProvider{}),
},
```

---

# 6. Registration

Endpoint:

```http
POST /api/register
```

Handler:

`handlers/registrations/register.go`

Validation:

`handlers/registrations/validation.go`

## 6.1 Request Structure

Example:

```json
{
    "name": "John",
    "email": "john@example.com",
    "password": "password123",
    "password_confirmation": "password123"
}
```

Mobile-only registration is also supported:

```json
{
    "name": "John",
    "mobile": "09195880123",
    "password": "password123",
    "password_confirmation": "password123"
}
```

Both email and mobile can also be supplied.

## 6.2 Validation Rules

- Name: optional, maximum 100 characters.
- Email: optional, valid email, maximum 100 characters.
- Mobile: optional, Iranian mobile number format.
- Password: required, minimum 8 characters.
- Password confirmation: must match the password.
- At least one of email or mobile must be supplied.

## 6.3 Mobile Normalization

Function:

```go
NormalizeMobile(value string) string
```

File:

`handlers/registrations/validation.go`

Accepted formats include:

```text
09195880123
989195880123
00989195880123
+989195880123
```

All accepted formats are converted to:

```text
+989195880123
```

This ensures consistent database storage and lookup.

## 6.4 Registration Process

1. Validate the request.
2. Normalize email and mobile.
3. Check email uniqueness.
4. Check mobile uniqueness.
5. Hash the password.
6. Create the user.
7. Generate a six-digit verification code.
8. Hash the verification code.
9. Store the hash and expiration timestamp.
10. Queue email or SMS delivery.

Database operations and queue dispatch are coordinated using a database transaction.

The queue dispatch receives the transaction context, so the framework's transaction-aware queue behavior delays dispatch until the transaction commits.

---

# 7. OTP Generation and Verification

## 7.1 OTP Generation

File:

`handlers/registrations/helpers.go`

Function:

```go
GenerateVerificationCode()
```

The OTP is:

- Six digits.
- Generated using `crypto/rand`.
- Zero-padded when necessary.
- Cryptographically secure.

Example:

```text
004281
```

The generated value is hashed before being stored.

## 7.2 OTP Configuration

File:

`services/services.go`

OTP configuration:

```go
type OTPConfig struct {
    TTL time.Duration
}
```

Environment variable:

```env
OTP_TTL=120s
```

Default value:

```text
120 seconds
```

The duration is configurable through environment variables.

The configuration parser:

- Uses `time.ParseDuration`.
- Rejects invalid duration strings.
- Rejects zero durations.
- Rejects negative durations.

## 7.3 Verification Code Expiration

The expiration timestamp is stored in:

```text
verification_expires_at
```

The expiration is calculated using the configured OTP TTL.

Example:

```text
OTP_TTL=120s
```

means the code is valid for two minutes.

## 7.4 Verify Registration

Endpoint:

```http
POST /api/verify-registration
```

Handler:

`handlers/registrations/verify_registration.go`

Example:

```json
{
    "email": "john@example.com",
    "code": "004281"
}
```

Mobile can be used instead of email.

Verification process:

1. Validate the request.
2. Find the user by email or normalized mobile.
3. Check whether the account is already verified.
4. Check whether the verification hash exists.
5. Check the expiration timestamp.
6. Compare the submitted code against the stored hash.
7. Set `verified_at`.
8. Clear `verify_code`.
9. Clear `verification_expires_at`.

If the code is invalid or expired, the endpoint returns a validation error.

If the account is already verified, the endpoint returns HTTP 409 Conflict.

The raw verification code is never returned in the HTTP response.

---

# 8. Resend Verification Code

Endpoint:

```http
POST /api/resend-verification-code
```

Handler:

`handlers/registrations/resend_verification_code.go`

Validation:

`handlers/registrations/resend_verification_code_validation.go`

## 8.1 Request

Email example:

```json
{
    "email": "john@example.com"
}
```

Mobile example:

```json
{
    "mobile": "09195880123"
}
```

At least one identifier is required.

## 8.2 Business Rules

The resend policy is based on the OTP expiration timestamp.

The agreed behavior is:

1. A newly generated OTP is valid for 120 seconds by default.
2. While the existing OTP is valid, another OTP cannot be requested.
3. Once the OTP expires, a new request can generate another code.
4. The new code replaces the previous hash.
5. The new expiration timestamp is calculated using the configured OTP TTL.
6. The previous OTP becomes invalid.
7. Verified accounts cannot request another code.
8. Unknown accounts receive the same generic response as other non-sendable cases.

No additional database column is needed because `verification_expires_at` already provides the required timing information.

## 8.3 Concurrency Protection

The handler uses:

```go
query.LockForUpdate().First(ctx)
```

The user row is locked inside a database transaction.

This prevents concurrent resend requests from both independently replacing the OTP.

PostgreSQL is used as the database, so row-level locking is supported.

## 8.4 Account Enumeration Protection

The endpoint uses a generic response:

```json
{
    "message": "در صورت وجود حساب کاربری و امکان ارسال مجدد، کد فعال‌سازی ارسال خواهد شد."
}
```

The same response is returned when:

- The account does not exist.
- The account is already verified.
- The current OTP is still valid.
- A resend is not possible.

This avoids revealing whether a particular email or mobile number belongs to an account.

---

# 9. Email Delivery

## 9.1 Verification Email

File:

`mails/verification_code.go`

The verification email contains:

- Activation code.
- Account activation instructions.
- Expiration duration.
- HTML content.
- Plain-text content.

The email expiration message is generated from the same configured TTL used by the application.

Examples:

| Configured TTL | Email text |
|---|---|
| 120s | 2 minutes |
| 180s | 3 minutes |

## 9.2 Gmail SMTP Transport

File:

`mailers/gmail.go`

A custom Gmail SMTP mailer was implemented.

It supports:

- SMTP connection.
- STARTTLS.
- TLS 1.2 minimum.
- SMTP authentication.
- Multiple recipients.
- MIME message generation.
- Context cancellation.
- Connection deadlines.
- Error wrapping for SMTP operations.

Gmail SMTP uses port 587 with STARTTLS.

The mailer is registered in:

`bootstrap/app.go`

```go
app.Mailer("gmail", &mailers.Gmail{
    Host:     env.String("MAIL_HOST", "smtp.gmail.com"),
    Port:     env.Int("MAIL_PORT", 587),
    Username: env.Require("MAIL_USERNAME"),
    Password: env.Require("MAIL_PASSWORD"),
})
```

The application uses Laravel Go Mail rather than sending SMTP messages directly from registration handlers.

---

# 10. SMS Mock Delivery

Real SMS provider integration has not been implemented yet.

For development and testing, a mock SMS delivery job is available.

File:

`jobs/write_sms_mock.go`

Job:

```go
WriteSMSMock
```

The process is:

1. Generate OTP.
2. Encrypt the OTP using Laravel Go Crypt.
3. Dispatch the SMS mock job.
4. The job decrypts the OTP.
5. Build a simulated SMS message.
6. Store the message in application storage.

The mock output includes:

- Recipient.
- Simulated message.
- Creation timestamp.

Files are stored under:

```text
sms-mock/
```

This provides a testable SMS workflow without depending on an external SMS provider.

## Delivery Priority

File:

`handlers/registrations/delivery.go`

The delivery function is:

```go
DeliverVerificationCode(...)
```

Rules:

- If email is provided, email delivery has priority.
- If email is absent and mobile exists, the SMS mock job is dispatched.
- If neither identifier exists, delivery returns an error.

The same delivery function is reused by registration and resend verification.

---

# 11. Authentication and JWT

## 11.1 Login

Endpoint:

```http
POST /api/login
```

Handler:

`handlers/auth/login.go`

Validation:

`handlers/auth/login_validation.go`

Example:

```json
{
    "email": "john@example.com",
    "password": "password123"
}
```

Mobile login is also supported:

```json
{
    "mobile": "09195880123",
    "password": "password123"
}
```

Rules:

- Exactly one identifier must be supplied.
- Email and mobile cannot be supplied simultaneously.
- Password is required.
- Password must have at least eight characters.
- Mobile is normalized before authentication.
- The account must be verified before login succeeds.

Credential verification uses Laravel Go Auth:

```go
auth.Validate[models.User](r, login, form.Password)
```

The application does not implement password verification manually.

## 11.2 JWT Configuration

File:

`services/services.go`

Configuration:

```go
type JWTConfig struct {
    Secret    string
    AccessTTL time.Duration
}
```

Environment variables:

```env
JWT_SECRET=your-secret
JWT_ACCESS_TTL=15m
```

Default access token lifetime:

```text
15 minutes
```

## 11.3 JWT Generation

File:

`services/jwt.go`

Function:

```go
GenerateAccessToken(userID int64)
```

JWT implementation uses:

```text
github.com/golang-jwt/jwt/v5
```

Signing algorithm:

```text
HS256
```

Registered claims:

- Subject: User ID
- IssuedAt
- ExpiresAt

The token subject contains the user's numeric ID.

## 11.4 JWT Parsing

Function:

```go
ParseAccessToken(tokenString string)
```

Validation includes:

- Non-empty token.
- Configured JWT secret.
- HS256 signing method.
- Allowed signing methods.
- Required expiration claim.
- Issued-at validation.
- Valid token signature.
- Valid numeric user ID in the subject.

## 11.5 Authentication Handler

File:

`handlers/auth/token.go`

Function:

```go
Authenticate(r *web.Request)
```

Process:

1. Read the Bearer token from the Authorization header.
2. Parse and validate the JWT.
3. Extract the User ID.
4. Find the user in PostgreSQL.
5. Return the authenticated user.

Invalid or missing tokens do not authenticate the request.

The handler is integrated with Laravel Go Auth middleware:

```go
auth.Via[models.User](authhandler.Authenticate)
```

## 11.6 Authentication Response

A successful login returns:

```json
{
    "access_token": "...",
    "token_type": "Bearer",
    "expires_in": 900,
    "user": {
        "id": 1,
        "name": "John",
        "email": "john@example.com",
        "mobile": null
    }
}
```

The `expires_in` value is expressed in seconds.

---

# 12. Authorization and Admin Middleware

File:

`middleware/admin.go`

Middleware:

```go
type Admin struct{}
```

The middleware reads the authenticated user from the request context.

Authorization rule:

```go
if user.Type != "admin" {
    // HTTP 403 Forbidden
}
```

The admin route is protected by both authentication and authorization middleware.

Example:

```go
admin := route.Middleware(
    auth.Via[models.User](authhandler.Authenticate),
    appmiddleware.Admin{},
)

admin.Get("/admin/me", authhandler.Me)
```

This separates two responsibilities:

- Authentication determines who the user is.
- Authorization determines whether that user has permission to access a resource.

A normal authenticated user receives HTTP 403 when accessing an admin-only route.

An unauthenticated request receives HTTP 401.

---

# 13. Current API Routes

All API endpoints are registered in:

`routes/api.go`

The current routes are:

| Method | Endpoint | Access | Purpose |
|---|---|---|---|
| GET | `/api/version` | Public | Framework version |
| POST | `/api/register` | Public | Register a user |
| POST | `/api/verify-registration` | Public | Verify registration |
| POST | `/api/resend-verification-code` | Public | Request a new OTP |
| POST | `/api/login` | Public | Authenticate user |
| GET | `/api/me` | Authenticated | Get current user |
| GET | `/api/admin/me` | Admin | Get current admin |

The `/api/me` endpoint is protected by JWT authentication.

The `/api/admin/me` endpoint requires both JWT authentication and the admin role.

---

# 14. Background Jobs and Queue Infrastructure

The application registers jobs through:

`jobs/jobs.go`

Current registered jobs include:

```go
var All = []any{
    QueueProbe{},
    WriteSMSMock{},
}
```

The queue probe job and command were added to verify queue infrastructure.

The command registry is maintained in:

`commands/commands.go`

Current registered commands include:

- Inspire
- ProbeQueue
- MailProbe

Queue dispatch is used by the SMS mock delivery workflow.

### Transaction-aware dispatch

Registration and resend operations pass the database transaction context to the queue dispatch function.

This allows Laravel Go's transaction-aware queue behavior to defer job dispatch until the transaction commits.

**Important distinction:** This is not a full Transactional Outbox implementation. A dedicated outbox table, publisher process, retry policy, and delivery tracking have not been implemented.

---

# 15. Testing

The project uses Go's testing package and Laravel Go's testing utilities.

## 15.1 Unit Tests

Current unit test coverage includes:

- Mobile number normalization.
- Login request validation.
- OTP configuration parsing.
- Default OTP TTL.
- Custom OTP TTL.
- Invalid OTP TTL.
- Zero OTP TTL.
- Negative OTP TTL.

## 15.2 Feature Tests

Current feature tests include:

- API version endpoint.
- Registration OTP expiration.
- Default OTP TTL of 120 seconds.
- Custom OTP TTL of 180 seconds.
- Admin route authentication.
- Admin role authorization.
- Welcome endpoint.

The admin feature test verifies:

| Scenario | Expected result |
|---|---|
| No JWT | HTTP 401 |
| Normal authenticated user | HTTP 403 |
| Admin authenticated user | HTTP 200 |

## 15.3 Commands Used During Development

Format Go source files:

```powershell
go fmt ./...
```

Run all tests:

```powershell
go test ./...
```

Build the complete application:

```powershell
go build ./...
```

Run a specific package's tests:

```powershell
go test ./handlers/registrations/...
```

## 15.4 Latest Verified Results

The following checks have completed successfully during the latest development steps:

```powershell
go fmt ./handlers/registrations/...
go test ./handlers/registrations/...
go fmt ./routes/...
go build ./...
```

The broader test run also passed for:

```powershell
go test ./mails/... ./handlers/registrations/... ./services/... ./tests/feature/... -v
```

The OTP configuration and registration expiration tests passed for both default and custom TTL values.

The resend endpoint has compiled successfully as part of the complete application build.

**Note:** The resend endpoint still needs dedicated feature tests and end-to-end Postman verification. A successful build alone does not prove all resend business scenarios work correctly at runtime.

---

# 16. Environment Configuration

The following environment variables are used by the implemented components.

```env
# Application
APP_NAME=Goparat
APP_ENV=local

# Database
DB_CONNECTION=pgsql
DB_HOST=127.0.0.1
DB_PORT=5432
DB_DATABASE=goparat
DB_USERNAME=postgres
DB_PASSWORD=your-password

# JWT
JWT_SECRET=your-secret
JWT_ACCESS_TTL=15m

# OTP
OTP_TTL=120s

# Gmail SMTP
MAIL_HOST=smtp.gmail.com
MAIL_PORT=587
MAIL_USERNAME=your-email@gmail.com
MAIL_PASSWORD=your-gmail-app-password
```

The exact environment variable names for database and application settings should remain aligned with the project's current `.env` and framework configuration.

Do not commit real credentials or secrets to Git.

The `.env.example` file still needs to be reviewed and updated to document all required application variables.

---

# 17. Important Architectural Decisions

The following decisions were made during implementation.

### 17.1 Official Laravel Go Architecture

The project uses Laravel Go's own:

- Routing
- Web requests and responses
- Validation
- Models
- Database transactions
- Authentication
- Middleware
- Queue
- Mail
- Crypt
- Storage

Gin and GORM are not part of this project.

### 17.2 Preserve the Existing Users Table

The existing users table remains the central user entity.

No separate OTP verification table has been introduced.

### 17.3 Store OTP Hashes, Not Raw Codes

Only the hashed OTP is stored in PostgreSQL.

Raw OTP values are delivered through email or the encrypted SMS mock job.

### 17.4 Reuse Delivery Logic

Registration and resend use the same delivery function.

This avoids duplicating email and SMS delivery logic.

### 17.5 Configurable OTP Lifetime

OTP lifetime is controlled through `OTP_TTL`.

The default is 120 seconds.

### 17.6 Generic Resend Response

Resend responses do not reveal whether an account exists or whether it is already verified.

### 17.7 Separate Authentication and Authorization

JWT middleware authenticates users.

Admin middleware checks the user's role.

These concerns are kept separate.

### 17.8 No Premature Database Changes

The existing migration structure is preserved unless a feature genuinely requires a schema change.

---

# 18. Features Not Implemented Yet

The following items are planned or remain incomplete.

| Feature | Status |
|---|---|
| Registration | Implemented |
| OTP generation | Implemented |
| OTP email delivery | Implemented |
| SMS mock delivery | Implemented |
| Registration verification | Implemented |
| Resend verification code | Implemented; runtime feature tests pending |
| Login | Implemented |
| JWT access token | Implemented |
| JWT authentication middleware | Implemented |
| Admin authorization middleware | Implemented |
| Refresh token | Not implemented |
| Token refresh endpoint | Not implemented |
| Token revocation / logout | Not implemented |
| Real SMS provider | Not implemented |
| Dedicated Transactional Outbox | Not implemented |
| Resend feature tests | Pending |
| Full Postman verification of resend | Pending |
| `.env.example` update | Pending |
| Password reset | Not implemented |
| User profile update | Not implemented |
| User authorization policies | Not implemented |
| Notifications | Not implemented |
| Media and video processing | Not implemented |
| Storage workflow beyond current SMS mock | Not implemented |
| Centralized exception handling review | Pending |
| Broader API integration tests | Pending |

---

# 19. Next Development Steps

Suggested implementation sequence:

1. Test resend verification through Postman.
2. Add feature tests for resend behavior:
   - Existing OTP has not expired.
   - Existing OTP has expired.
   - Verified account.
   - Unknown account.
   - New OTP replaces the previous OTP.
   - Concurrent resend requests.
3. Review and update `.env.example`.
4. Implement refresh token architecture.
5. Implement token refresh endpoint.
6. Implement logout and token revocation.
7. Review API error response consistency.
8. Implement authorization policies for application resources.
9. Implement password reset.
10. Implement notification architecture.
11. Implement real SMS provider integration.
12. Implement media and video processing.
13. Implement dedicated Transactional Outbox if reliable event publication across database and message broker becomes necessary.
14. Expand automated tests and deployment configuration.

---

# 20. Current Development Status

At this point, the project has a working foundation for:

- PostgreSQL-backed users.
- Registration and verification.
- Configurable OTP expiration.
- Resend verification code.
- Gmail email delivery.
- Mock SMS delivery.
- Queue infrastructure.
- Login using email or mobile.
- JWT access token generation and validation.
- Authenticated API routes.
- Admin-only routes.

The next immediate task is to verify the resend workflow with automated feature tests and Postman, then proceed to refresh token architecture.

**Project repository:**  
https://github.com/ahmadidev21/goparat
