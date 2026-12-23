# Hitung Gizi API (Fase 1)

Backend **Go Fiber + MySQL** untuk aplikasi kalkulator gizi gratis berbasis **Login & Role (`user` / `admin`)**.

## 1. Persiapan Database MySQL

Buat database dan jalankan migrasi awal:

```sql
CREATE DATABASE hitung_gizi CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci;
```

Lalu import file `migrations/001_init.sql`:

```powershell
mysql -u root -p hitung_gizi < migrations/001_init.sql
```

## 2. Konfigurasi Environment

Salin `.env.example` menjadi `.env` lalu sesuaikan kredensial MySQL dan `JWT_SECRET`:

```powershell
Copy-Item .env.example .env
```

## 3. Menjalankan Server

```powershell
go mod tidy
go run ./cmd/server
```

Health check: `GET http://localhost:8080/health`

## 4. Endpoint Fase 1

| Method | Endpoint | Akses |
|---|---|---|
| `GET` | `/health` | Publik |
| `POST` | `/api/v1/auth/register` | Publik (role default `user`) |
| `POST` | `/api/v1/auth/login` | Publik |
| `GET` | `/api/v1/auth/me` | Login |
| `GET` | `/api/v1/calculators` | Publik (`?q=`, `?category=`) |
| `GET` | `/api/v1/calculators/:slug` | Publik |
| `POST` | `/api/v1/calculators/:slug/calculate` | Login (`user`/`admin`) |
| `GET` | `/api/v1/admin/users` | `admin` |
| `PATCH` | `/api/v1/admin/users/:id` | `admin` |
| `POST` | `/api/v1/admin/calculators` | `admin` |
| `PATCH` | `/api/v1/admin/calculators/:slug` | `admin` |

> Untuk menjadikan sebuah akun sebagai `admin` pertama kali:
> ```sql
> UPDATE users SET role = 'admin' WHERE email = 'email-anda@contoh.com';
> ```
