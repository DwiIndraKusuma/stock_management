# API Payloads untuk Populate Data Inventory

## Cara 1: Menggunakan SQL Script (Paling Cepat)

```bash
# Jalankan seed data SQL
psql -U postgres -d smart_inventory -f migrations/002_seed_data.sql
```

## Cara 2: Menggunakan API Endpoints

### Step 1: Create Customers

```bash
# Customer 1
curl -X POST http://localhost:8080/api/customers \
  -H "Content-Type: application/json" \
  -d '{"name": "PT ABC Trading"}'

# Customer 2
curl -X POST http://localhost:8080/api/customers \
  -H "Content-Type: application/json" \
  -d '{"name": "CV XYZ Supplier"}'

# Customer 3
curl -X POST http://localhost:8080/api/customers \
  -H "Content-Type: application/json" \
  -d '{"name": "UD Makmur Jaya"}'

# Customer 4
curl -X POST http://localhost:8080/api/customers \
  -H "Content-Type: application/json" \
  -d '{"name": "PT Sejahtera Bersama"}'

# Customer 5
curl -X POST http://localhost:8080/api/customers \
  -H "Content-Type: application/json" \
  -d '{"name": "CV Barokah Mandiri"}'
```

**Note:** Endpoint `/api/customers` belum dibuat. Gunakan SQL script atau buat endpoint terlebih dahulu.

### Step 2: Create Inventory

Setelah customers dibuat (dapat ID dari response), gunakan ID tersebut untuk create inventory:

```bash
# Inventory 1
curl -X POST http://localhost:8080/api/inventory \
  -H "Content-Type: application/json" \
  -d '{
    "sku": "SKU-001",
    "name": "Laptop Dell Inspiron 15",
    "customer_id": 1,
    "physical_stock": 50,
    "available_stock": 50
  }'

# Inventory 2
curl -X POST http://localhost:8080/api/inventory \
  -H "Content-Type: application/json" \
  -d '{
    "sku": "SKU-002",
    "name": "Mouse Wireless Logitech",
    "customer_id": 1,
    "physical_stock": 200,
    "available_stock": 200
  }'

# Inventory 3
curl -X POST http://localhost:8080/api/inventory \
  -H "Content-Type: application/json" \
  -d '{
    "sku": "SKU-003",
    "name": "Keyboard Mechanical RGB",
    "customer_id": 1,
    "physical_stock": 75,
    "available_stock": 75
  }'
```

## Cara 3: Menggunakan Postman/Thunder Client

### Import Collection

Buat collection dengan requests berikut:

**1. Create Customer**
- Method: `POST`
- URL: `http://localhost:8080/api/customers`
- Body (JSON):
```json
{
  "name": "PT ABC Trading"
}
```

**2. Create Inventory**
- Method: `POST`
- URL: `http://localhost:8080/api/inventory`
- Body (JSON):
```json
{
  "sku": "SKU-001",
  "name": "Laptop Dell Inspiron 15",
  "customer_id": 1,
  "physical_stock": 50,
  "available_stock": 50
}
```

## Payload Lengkap untuk Semua Inventory

Lihat file `scripts/seed_data.json` untuk payload lengkap semua data.

## Quick Test dengan SQL

Cara tercepat adalah langsung insert via SQL:

```sql
-- Connect ke database
psql -U postgres -d smart_inventory

-- Run seed script
\i migrations/002_seed_data.sql

-- Atau copy-paste langsung:
INSERT INTO customers (name) VALUES
    ('PT ABC Trading'),
    ('CV XYZ Supplier'),
    ('UD Makmur Jaya'),
    ('PT Sejahtera Bersama'),
    ('CV Barokah Mandiri');

INSERT INTO inventories (sku, name, customer_id, physical_stock, available_stock) VALUES
    ('SKU-001', 'Laptop Dell Inspiron 15', 1, 50, 50),
    ('SKU-002', 'Mouse Wireless Logitech', 1, 200, 200),
    ('SKU-003', 'Keyboard Mechanical RGB', 1, 75, 75),
    ('SKU-004', 'Monitor LG 24 inch', 2, 30, 30),
    ('SKU-005', 'Webcam HD 1080p', 2, 100, 100);
```
