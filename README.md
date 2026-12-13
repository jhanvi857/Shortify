# Shortify

A full-stack URL shortener built with Go, PostgreSQL, and vanilla HTML/CSS/JavaScript. Users sign up or log in to create shortened URLs with optional custom aliases, configurable expiration windows, QR code generation, and a personal links dashboard.

---

## Tech Stack

- **Backend**: Go (`net/http` standard library router, `database/sql`)
- **Database**: PostgreSQL (`github.com/lib/pq`)
- **Config**: Environment variables via `github.com/joho/godotenv`
- **Auth & Crypto**: Go standard library (`crypto/hmac`, `crypto/sha256`, `crypto/rand`, `crypto/subtle`)
- **Frontend**: HTML5, CSS3, Vanilla JavaScript, QRious (client-side QR code canvas)

---

## Project Structure

```text
URL-Shortner/
|-- index.html                          # Main UI, auth gate, form, result card, dashboard table
|-- styles.css                          # Application theme and layout styles
|-- app.js                              # Frontend state, API calls, QR code rendering, toasts
|-- README.md
`-- backend/
    |-- go.mod
    |-- cmd/server/main.go              # Entrypoint, DB connection, schema check, HTTP routes
    |-- migrations/001_create_urls.sql  # PostgreSQL schema (users, urls)
    `-- internal/
        |-- auth/auth.go                # PBKDF2-HMAC-SHA256 password hashing & HMAC session tokens
        |-- config/config.go            # PORT, DATABASE_URL, SESSION_SECRET loader
        |-- handler/
        |   |-- auth_handler.go         # /api/auth/* HTTP handlers
        |   `-- handler.go              # /api/shorten, /api/urls*, /{code} HTTP handlers
        |-- middleware/
        |   |-- auth.go                 # OptionalAuth cookie verification -> request context
        |   `-- logger.go               # Request method, path, status, duration logger
        |-- model/
        |   |-- url.go                  # URL struct
        |   `-- user.go                 # User struct
        |-- repository/
        |   |-- url_repo.go             # PostgreSQL CRUD for urls
        |   `-- user_repo.go            # PostgreSQL CRUD for users
        `-- service/
            |-- auth_service.go         # Signup & login validation/business logic
            `-- url_service.go          # URL validation, alias/code generation, expiry logic
```

---

## How the System Works

### 1. Authentication Flow

Access to URL shortening and link management is gated behind user authentication:

1. **Session Check on Page Load**:
   - `app.js` calls `GET /api/auth/me`.
   - If authenticated, `#auth-gate` is hidden, `#app-main` is shown, and `GET /api/urls` loads the user's links.
   - If not authenticated (`401`), `#app-main` stays hidden and the Login / Sign up card (`#auth-gate`) is displayed.

2. **Signup (`POST /api/auth/signup`)**:
   - Validates `username` (`3-32` characters, matching `^[a-zA-Z0-9_]+$`) and `password` (minimum `6` characters).
   - `auth.HashPassword` generates a 16-byte random salt and derives a 32-byte key using PBKDF2-HMAC-SHA256 (`100,000` iterations), stored as `<hex_salt>$<hex_key>` in `users.password_hash`.
   - Duplicate usernames are rejected by the database `UNIQUE` constraint and returned as `409 Conflict`.

3. **Login (`POST /api/auth/login`)**:
   - Looks up the user by `username` and verifies the password in constant time (`subtle.ConstantTimeCompare`).

4. **Session Cookies & Middleware**:
   - On signup or login, `auth.SignToken` creates an HMAC-SHA256 signed token containing `userID|username|expiresUnix` (7-day TTL) and stores it in an `HttpOnly`, `SameSite=Lax` cookie named `shortify_session`.
   - `middleware.OptionalAuth` wraps all routes, verifies the cookie on each request, and attaches `AuthUser{ID, Username}` to `r.Context()`.
   - `POST /api/auth/logout` clears the cookie (`MaxAge: -1`).

---

### 2. Short Code and Custom Alias Creation

When an authenticated user submits the form (`POST /api/shorten` with `{ url, custom_alias, expiry }`):

1. **Authorization**:
   - `URLHandler.Shorten` checks `middleware.UserFromContext(r.Context())`. Unauthenticated requests receive `401 Unauthorized`.

2. **URL & Expiry Validation**:
   - `URLService.Shorten` trims whitespace and validates that the URL parses cleanly with a non-empty host and an `http` or `https` scheme (`400 Bad Request` otherwise).
   - `parseExpiry` converts `expiry` into `*time.Time`:
     - `"24h"` -> `now + 24 hours`
     - `"7d"` -> `now + 7 days`
     - `"30d"` -> `now + 30 days`
     - `"never"` or `""` -> `nil` (stored as SQL `NULL`, never expires)

3. **Code / Alias Mapping**:
   - Both generated short codes and user-supplied custom aliases are stored in the same unique `urls.short_code` column so resolution uses one unified lookup path:
   - **If `custom_alias` is provided**:
     - Validated against `^[a-zA-Z0-9-_]+$` and checked against reserved paths (`api`, `styles.css`, `app.js`).
     - Inserted directly as `short_code`. If it already exists (`pq` unique violation `23505`), the API returns `409 Conflict`.
   - **If `custom_alias` is empty**:
     - `randomCode(6)` generates a 6-character code from the 62-character alphanumeric alphabet (`a-z`, `A-Z`, `0-9`).
     - Inserted with up to 3 automatic retries if a random collision occurs on `short_code`.

4. **Persistence & Response**:
   - `URLRepo.Save` inserts `(short_code, long_url, user_id, expires_at)` into `urls` and returns `id` and `created_at`.
   - The handler returns `201 Created` with `short_code`, `short_url`, `long_url`, `created_at`, and `expires_at`.
   - The frontend renders the result card, generates a QR code on `#qr-code-canvas` using `QRious`, and refreshes the user's dashboard table.

---

### 3. Link Resolution & Redirect Flow

When anyone visits `GET /{code}` (authentication is not required to follow a short link):

1. `URLHandler.Redirect` extracts `{code}` via `r.PathValue("code")` and calls `URLService.Resolve(code)`.
2. `URLRepo.FindByCode` queries `urls WHERE short_code = $1`.
   - If no row exists, returns `404 Not Found`.
3. `URLService.Resolve` checks `u.ExpiresAt`:
   - If `ExpiresAt != nil` and `time.Now().After(*u.ExpiresAt)`, returns `410 Gone` (`This short link has expired.`).
4. Otherwise, responds with `302 Found` redirecting to `u.LongURL`.

---

### 4. Dashboard & Link Management

- `GET /api/urls`: Returns all rows in `urls` where `user_id` matches the authenticated user, ordered by `created_at DESC`.
- `DELETE /api/urls/{code}`: Deletes the link only if both `short_code` and `user_id` match the authenticated user.
- `DELETE /api/urls`: Deletes all links belonging to the authenticated user.

---

## Database Schema

Defined in `backend/migrations/001_create_urls.sql`:

- **`users`**: `id` (`SERIAL PRIMARY KEY`), `username` (`TEXT NOT NULL UNIQUE`), `password_hash` (`TEXT NOT NULL`), `created_at` (`TIMESTAMPTZ DEFAULT NOW()`)
- **`urls`**: `id` (`SERIAL PRIMARY KEY`), `short_code` (`TEXT NOT NULL UNIQUE`), `long_url` (`TEXT NOT NULL`), `user_id` (`INT NOT NULL REFERENCES users(id) ON DELETE CASCADE`), `expires_at` (`TIMESTAMPTZ`), `created_at` (`TIMESTAMPTZ DEFAULT NOW()`)

On startup, `main.go` also runs `ALTER TABLE urls ADD COLUMN IF NOT EXISTS expires_at TIMESTAMPTZ` to keep existing databases in sync.

---

## API Endpoints

| Method | Path | Auth Required | Description |
| :--- | :--- | :--- | :--- |
| `POST` | `/api/auth/signup` | No | Create a user account and set session cookie |
| `POST` | `/api/auth/login` | No | Authenticate user and set session cookie |
| `POST` | `/api/auth/logout` | No | Clear session cookie |
| `GET` | `/api/auth/me` | Yes | Return currently authenticated user (`id`, `username`) |
| `POST` | `/api/shorten` | Yes | Shorten a URL with optional custom alias and expiry |
| `GET` | `/api/urls` | Yes | List all shortened URLs owned by the current user |
| `DELETE` | `/api/urls/{code}` | Yes | Delete a specific URL owned by the current user |
| `DELETE` | `/api/urls` | Yes | Delete all URLs owned by the current user |
| `GET` | `/{code}` | No | Resolve `short_code` and redirect (`302`) or return `404`/`410` |

---

## Running Locally

1. **Create a PostgreSQL database** and apply `backend/migrations/001_create_urls.sql`:
   ```sql
   -- Run contents of backend/migrations/001_create_urls.sql against your database
   ```

2. **Configure environment variables** in `backend/.env`:
   ```env
   DATABASE_URL=postgres://user:password@localhost:5432/shortify?sslmode=disable
   PORT=8080
   SESSION_SECRET=replace-with-a-long-random-secret
   ```
   - `DATABASE_URL` is required.
   - `PORT` defaults to `8080`.
   - `SESSION_SECRET` defaults to a development fallback if omitted.

3. **Start the server**:
   ```powershell
   cd backend
   go run ./cmd/server
   ```

4. **Open in browser**:
   Visit `http://localhost:8080` (the Go server serves both the frontend assets and the API on the same origin).
