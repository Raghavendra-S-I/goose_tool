# 🦆 Goose Migration Demo (Golang)

A fully working Go project that demonstrates how to use the **Goose migration tool** with a real API and PostgreSQL.

## 🚀 Features
- Goose DB migrations
- Auto-run migrations at server startup
- Clean project structure
- API to fetch users
- Postgres connection pooling
- Environment config support

---

## 📦 Project Structure

goose_migration_demo/
├── cmd/server/main.go
├── internal/api/handlers.go
├── internal/db/connect.go
├── migrations/*.sql
└── .env


---

## ▶️ Run Project

### 1️⃣ Install goose
```bash
go install github.com/pressly/goose/v3/cmd/goose@latest
