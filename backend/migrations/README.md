# Database Migrations

## Current Setup

Saat ini project menggunakan **GORM AutoMigrate** yang otomatis menjalankan migration saat aplikasi start. Migration otomatis ini ada di `backend/internal/database/postgres.go`.

## Opsi Migration

### 1. AutoMigrate (Saat Ini - Otomatis)

**Cara kerja:**
- Migration otomatis berjalan saat aplikasi start
- GORM akan membuat/update tabel berdasarkan models
- Tidak perlu menjalankan command manual

**Kelebihan:**
- Mudah dan cepat untuk development
- Tidak perlu manage migration files
- Otomatis sync dengan models

**Kekurangan:**
- Tidak ada version control untuk migration
- Sulit untuk rollback
- Tidak ideal untuk production

### 2. Manual SQL Migration (Disarankan untuk Production)

**Cara menggunakan:**

1. **Jalankan migration SQL manual:**
```bash
# Connect ke PostgreSQL
psql -U postgres -d smart_inventory

# Atau menggunakan file
psql -U postgres -d smart_inventory -f migrations/001_initial_schema.sql
```

2. **Nonaktifkan AutoMigrate:**
Edit `backend/internal/database/postgres.go` dan comment bagian AutoMigrate:

```go
// Comment atau hapus bagian ini:
// err = db.AutoMigrate(
//     &models.Customer{},
//     &models.Inventory{},
//     ...
// )
```

3. **Gunakan migration tool (opsional):**
Install `golang-migrate`:
```bash
# Windows (dengan Chocolatey)
choco install golang-migrate

# Atau download dari: https://github.com/golang-migrate/migrate/releases
```

Kemudian jalankan:
```bash
migrate -path ./migrations -database "postgres://user:password@localhost:5432/smart_inventory?sslmode=disable" up
```

### 3. Migration Command (Simple)

Untuk project ini, sudah disediakan simple migration command di `backend/cmd/migrate/main.go`:

```bash
# Run migrations
go run cmd/migrate/main.go up

# Create new migration
go run cmd/migrate/main.go create add_new_column
```

**Note:** Command ini masih sederhana. Untuk production, disarankan menggunakan `golang-migrate` atau tool migration lainnya.

## Rekomendasi

### Development
- Gunakan **AutoMigrate** (seperti sekarang) - lebih cepat dan mudah

### Production
- Gunakan **Manual SQL Migration** dengan tool seperti `golang-migrate`
- Version control semua migration files
- Test migration di staging environment dulu
- Buat backup database sebelum migration

## Migration Files

- `001_initial_schema.sql` - Initial database schema
- Tambahkan migration files baru dengan format: `002_description.sql`, `003_description.sql`, dst.

## Tips

1. **Selalu backup database** sebelum migration di production
2. **Test migration** di development/staging dulu
3. **Review SQL migration** sebelum dijalankan
4. **Document perubahan** di migration file
5. **Gunakan transaction** untuk migration yang kompleks
