# Setup Guide - First Time Running

Panduan lengkap untuk setup dan running aplikasi Smart Inventory Core System untuk pertama kali.

## Prerequisites

Pastikan sudah terinstall:
- ✅ **Go 1.24** atau higher
- ✅ **Node.js 24.12** atau higher  
- ✅ **PostgreSQL** 12 atau higher
- ✅ **Git** (optional)

## Step 1: Clone/Download Project

```bash
# Jika dari git
git clone <repository-url>
cd stock_management

# Atau jika sudah ada, pastikan di folder project
cd c:\laragon\www\stock_management
```

## Step 2: Setup Database PostgreSQL

### 2.1. Buat Database

Buka PostgreSQL (via pgAdmin, psql, atau command line):

```sql
-- Login ke PostgreSQL
psql -U postgres

-- Buat database
CREATE DATABASE smart_inventory;

-- Verifikasi database dibuat
\l
```

### 2.2. Pilih Migration Method

**Opsi A: AutoMigrate (Recommended untuk Development)**
- Tidak perlu action manual
- Migration otomatis saat server start
- Skip ke Step 3

**Opsi B: Manual SQL Migration (Recommended untuk Production)**
```bash
# Jalankan migration SQL
psql -U postgres -d smart_inventory -f backend/migrations/001_initial_schema.sql

# Atau jika pakai Laragon, bisa via phpPgAdmin atau command:
cd backend
psql -U postgres -d smart_inventory < migrations/001_initial_schema.sql
```

## Step 3: Setup Backend (Go)

### 3.1. Navigate ke Backend Folder

```bash
cd backend
```

### 3.2. Install Dependencies

```bash
go mod download
```

### 3.3. Setup Environment Variables

Buat file `.env` di folder `backend/`:

```bash
# Copy dari .env.example (jika ada)
# Atau buat manual:

DB_HOST=localhost
DB_USER=postgres
DB_PASSWORD=postgres
DB_NAME=smart_inventory
DB_PORT=5432
SERVER_PORT=8080
GIN_MODE=debug
```

**Untuk Laragon:**
- `DB_HOST=localhost` (default)
- `DB_USER=postgres` (default Laragon)
- `DB_PASSWORD=root` (default Laragon, atau sesuai setting Anda)
- `DB_PORT=5432` (default PostgreSQL)

### 3.4. (Optional) Nonaktifkan AutoMigrate

Jika sudah pakai manual migration di Step 2.2, edit `backend/internal/database/postgres.go`:

```go
// Comment bagian AutoMigrate (line 32-39):
// err = db.AutoMigrate(
//     &models.Customer{},
//     &models.Inventory{},
//     &models.StockIn{},
//     &models.StockOut{},
//     &models.TransactionLog{},
// )
```

### 3.5. Run Backend Server

```bash
go run cmd/server/main.go
```

**Expected Output:**
```
Database connected and migrated successfully
Server starting on :8080
```

✅ Backend berjalan di `http://localhost:8080`

**Troubleshooting:**
- Jika error "connection refused": Pastikan PostgreSQL running
- Jika error "database does not exist": Buat database dulu (Step 2.1)
- Jika error "authentication failed": Cek username/password di `.env`

## Step 4: Setup Frontend (React)

### 4.1. Buka Terminal Baru

Buka terminal/command prompt baru (biarkan backend tetap running).

### 4.2. Navigate ke Frontend Folder

```bash
cd frontend
```

### 4.3. Install Dependencies

```bash
npm install
```

**Note:** Ini mungkin butuh beberapa menit pertama kali.

### 4.4. Run Frontend Development Server

```bash
npm run dev
```

**Expected Output:**
```
  VITE v5.4.0  ready in 500 ms

  ➜  Local:   http://localhost:3000/
  ➜  Network: use --host to expose
```

✅ Frontend berjalan di `http://localhost:3000`

## Step 5: Verify Setup

### 5.1. Test Backend API

Buka browser atau gunakan curl:

```bash
# Health check
curl http://localhost:8080/health

# Expected response:
# {"status":"ok"}
```

Atau buka di browser: `http://localhost:8080/health`

### 5.2. Test Frontend

Buka browser: `http://localhost:3000`

Anda harus melihat:
- ✅ Navigation bar dengan menu: Inventory, Stock In, Stock Out, Reports
- ✅ Halaman Inventory Management

### 5.3. Test Database Connection

Cek apakah tabel sudah dibuat:

```sql
-- Login ke PostgreSQL
psql -U postgres -d smart_inventory

-- List semua tabel
\dt

-- Expected tables:
-- customers
-- inventories
-- stock_ins
-- stock_outs
-- transaction_logs
-- schema_migrations (jika pakai manual migration)
```

## Step 6: Seed Data (Optional)

Untuk testing, bisa tambahkan data sample:

```sql
-- Insert sample customer
INSERT INTO customers (name) VALUES ('Customer A'), ('Customer B');

-- Insert sample inventory
INSERT INTO inventories (sku, name, customer_id, physical_stock, available_stock)
VALUES 
    ('SKU001', 'Product A', 1, 100, 100),
    ('SKU002', 'Product B', 1, 50, 50),
    ('SKU003', 'Product C', 2, 200, 200);
```

Atau bisa via API setelah aplikasi running.

## Quick Start Commands

**Terminal 1 - Backend:**
```bash
cd backend
go run cmd/server/main.go
```

**Terminal 2 - Frontend:**
```bash
cd frontend
npm run dev
```

**Terminal 3 - Database (jika perlu):**
```bash
psql -U postgres -d smart_inventory
```

## Troubleshooting

### Backend tidak bisa connect ke database
- ✅ Pastikan PostgreSQL service running
- ✅ Cek `.env` file dengan credentials yang benar
- ✅ Test connection: `psql -U postgres -d smart_inventory`

### Frontend tidak bisa connect ke backend
- ✅ Pastikan backend running di port 8080
- ✅ Cek `vite.config.ts` proxy configuration
- ✅ Cek browser console untuk error

### Migration error
- ✅ Jika pakai AutoMigrate: Pastikan database kosong atau hapus tabel yang conflict
- ✅ Jika pakai manual: Pastikan SQL file dijalankan dengan benar
- ✅ Cek PostgreSQL logs untuk detail error

### Port already in use
- ✅ Backend: Ubah `SERVER_PORT` di `.env` (default: 8080)
- ✅ Frontend: Vite akan auto-increment port jika 3000 sudah digunakan

## Next Steps

Setelah setup berhasil:

1. ✅ Test fitur Inventory Management
2. ✅ Test Stock In workflow
3. ✅ Test Stock Out two-phase process
4. ✅ Test Reports
5. ✅ Baca `README.md` untuk detail fitur

## Support

Jika ada masalah:
1. Cek error message di terminal
2. Cek `README.md` untuk dokumentasi lengkap
3. Cek `backend/migrations/README.md` untuk info migration

---

**Selamat! Aplikasi sudah siap digunakan! 🎉**
