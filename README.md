# Payment Dashboard Fullstack Challenge

A simple fullstack payment dashboard built with:

- **Backend**: Go (Chi, OpenAPI, SQLite)
- **Frontend**: Nuxt 4 (NuxtUI, Typescript)
- **Auth**: JWT
- **API Spec**: OpenAPI 3 (oapi-codegen)

---

## Features

### Backend
- JWT Authentication (Login)
- Payment listing
- Filter by status
- Sorting (`-created_at`, `amount`, etc.)
- OpenAPI validation middleware

### Frontend
- Login page
- Dashboard with:
  - Payment table
  - Status filtering
  - Summary widget (total, completed, processing,failed)

---

## Quick Setup & Run

### Run with Docker

To spin up the entire stack (Frontend + Backend + Database):
   ```bash
   git clone https://github.com/FrHaN23/payment-dashboard-fullstack-challenge

   cd payment-dashboard-fullstack-challenge

   docker compose up --build
   ```
---

## step-by-step setup and guide

This guide helps you run the project without Docker (manual setup for backend and frontend).



### Prerequisites

Make sure you have installed:

- Go (>= 1.25)
- Node.js (>= 20)
- pnpm or npm
- SQLite (optional, bundled with Go driver)

---

#### Backend Setup (Go)

##### 1. Navigate to backend

```bash
cd backend
```

#### 2. Install dependencies

```bash
go mod tidy
```

#### 3. Set environment variables

Create `.env` file:

```env
HTTP_ADDR=:5050
OPENAPIYAML_LOCATION=./openapi.yaml
JWT_SECRET=your-very-secret
JWT_EXPIRED=24h
```

#### 4. Run backend

```bash
go run main.go
```

Backend will run at:

```
http://localhost:5050
```
---

#### Frontend Setup (Nuxt)

##### 1. Installing pnpm
Before starting, ensure you have pnpm installed. If you don't have it, you can enable it via Node's built-in manager:
```bash
corepack enable && corepack prepare pnpm@latest --activate
```

##### 1. Navigate to frontend

```bash
cd frontend
```

##### 2. Install dependencies

```bash
pnpm install
```

##### 3. Set environment variable

Create `.env` file:

```env
NUXT_PUBLIC_API_BASE=http://localhost:5050
```

##### 4. Run frontend

```bash
npm run dev
```

Frontend will run at:

```
http://localhost:3000
```

---

## Building the app
If you need to build the project for a production environment without using Docker:

### Backend (Binary Compilation)
This creates a single executable file.
```bash
cd backend
# For SQLite support, CGO must be enabled
CGO_ENABLED=1 GOOS=linux go build -o payment-backend .

# To run the production binary:
./payment-backend
```

### Frontend (Nitro Deployment)
Nuxt 4 builds a highly optimized Node.js server.
```bash
cd frontend
pnpm build

# The output is generated in the .output folder.
# To run the production server:
node .output/server/index.mjs
```

## Access

- Frontend: http://localhost:3000
- Backend: http://localhost:5050
- Swagger: http://localhost:5050/swagger

---

## Authentication

### Login

POST /dashboard/v1/auth/login

Body:
{
  "email": "cs@test.com",
  "password": "password"
}

Use token:
Authorization: Bearer <token>

---

## Payments API

GET /dashboard/v1/payments

Query:
- sort=-created_at
- status=completed
- id=1

---

## Testing

go test ./...

---

## Database

- SQLite
- Auto migration + seed (~100 payments) on startup

---

## Test Accounts

- cs@test.com / password
- operation@test.com / password

---

## Development Notes

- CGO & SQLite: The backend is compiled with CGO_ENABLED=1 on an Alpine builder stage to support the go-sqlite3 driver.

- Tested on Environment Variables
   - Environment Variables (Frontend):
      ```bash
      NUXT_PUBLIC_API_BASE=http://localhost:5050 // used for base api
      ```
   - Enviroment Variables (Backend):
      ```bash
         # HTTP
         HTTP_ADDR=:5000
         OPENAPIYAML_LOCATION=../openapi.yaml

         # JWT
         JWT_SECRET=your-very-secret
         JWT_EXPIRED=24h
      ```
### Common issues
#### CORS Error
- Make sure backend allows:
```
http://localhost:3000
```

#### API not reachable
- Ensure backend is running on port 5050
- Check frontend env points to correct URL

#### Port already in use
- Change port in `.env` or kill process