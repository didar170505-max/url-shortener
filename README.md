# URL Shortener Service (Go + Gin + PostgreSQL + GORM)

Clean-architecture URL shortener with JWT auth.

## Setup

1. Create a `.env` from the example:

```powershell
Copy-Item .env.example .env
```

2. Start PostgreSQL (recommended: Docker):

```powershell
docker compose up -d
```

If you're not using Docker, ensure PostgreSQL is running and create the database:

```sql
CREATE DATABASE url_shortener;
```

3. Run the API:

```powershell
go run .\cmd\api
```

GORM auto-migrates tables on startup.

## Endpoints

### Auth
- `POST /register`
- `POST /login`

### URL
- `POST /shorten` (JWT required)
- `GET /:shortCode` (redirect)
- `GET /urls` (JWT required)
- `GET /urls/:id` (JWT required)
- `PUT /urls/:id` (JWT required)
- `DELETE /urls/:id` (JWT required)
- `GET /stats/:shortCode`

### Misc
- `GET /health`

## JWT

Send the token in:

`Authorization: Bearer <token>`

