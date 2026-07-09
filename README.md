# josjis merch — E-Commerce Microservices

Monorepo untuk aplikasi e-commerce **josjis merch** dengan arsitektur microservice.

## Services

| Service | Framework | Port | Database |
|---|---|---|---|
| `frontend` | Next.js (TypeScript) | 3000 | — |
| `gateway` | NestJS (TypeScript) | 3001 | — |
| `catalog-service` | NestJS (TypeScript) | 3002 | PostgreSQL (`catalog_db`) |
| `cart-service` | NestJS (TypeScript) | 3003 | Redis |
| `user-service` | NestJS (TypeScript) | 3004 | PostgreSQL (`user_db`) |
| `order-service` | Go + Fiber | 3005 | PostgreSQL (`order_db`) |

## Prasyarat

- [Docker](https://www.docker.com/) & [Docker Compose](https://docs.docker.com/compose/) v2+

## Cara Menjalankan

### 1. Salin dan isi file environment

```bash
# Root
cp .env.example .env

# Tiap service
cp gateway/.env.example          gateway/.env
cp catalog-service/.env.example  catalog-service/.env
cp cart-service/.env.example     cart-service/.env
cp user-service/.env.example     user-service/.env
cp order-service/.env.example    order-service/.env
```

Edit setiap `.env` dan isi nilai yang kosong (minimal `POSTGRES_USER`, `POSTGRES_PASSWORD`, dan `JWT_SECRET`).

### 2. Jalankan semua service

```bash
docker compose up --build
```

Untuk berjalan di background:

```bash
docker compose up --build -d
```

### 3. Cek status

```bash
docker compose ps
```

### 4. Lihat logs

```bash
# Semua service
docker compose logs -f

# Service tertentu
docker compose logs -f gateway
docker compose logs -f order-service
```

### 5. Hentikan semua service

```bash
docker compose down

# Hapus juga volumes (database data)
docker compose down -v
```

## Struktur Folder

```
e-commerce-microservices/
├── frontend/            # Next.js
├── gateway/             # NestJS — API Gateway + JWT verification
├── catalog-service/     # NestJS — Product catalog (PostgreSQL)
├── cart-service/        # NestJS — Shopping cart (Redis)
├── user-service/        # NestJS — User auth & profile (PostgreSQL)
├── order-service/       # Go Fiber — Order management (PostgreSQL)
│   ├── cmd/
│   │   └── main.go
│   ├── internal/
│   │   ├── config/
│   │   ├── handlers/
│   │   └── routes/
│   └── go.mod
├── scripts/
│   └── init-multiple-dbs.sh  # Auto-creates catalog_db, user_db, order_db
├── docker-compose.yml
├── .env.example
└── .gitignore
```

## Database

PostgreSQL berjalan sebagai satu container (`josjis-postgres`) dengan **tiga database terpisah** yang dibuat otomatis saat pertama kali dijalankan:

| Database | Digunakan oleh |
|---|---|
| `catalog_db` | catalog-service |
| `user_db` | user-service |
| `order_db` | order-service |

Redis berjalan sebagai container terpisah (`josjis-redis`) untuk cart-service.
