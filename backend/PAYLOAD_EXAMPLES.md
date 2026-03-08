# Payload Examples untuk Populate Data

## Cara Tercepat: SQL Script

```bash
# Jalankan seed data SQL (paling cepat dan mudah)
psql -U postgres -d smart_inventory -f migrations/002_seed_data.sql
```

Atau langsung via psql:
```sql
psql -U postgres -d smart_inventory

-- Copy paste isi dari migrations/002_seed_data.sql
```

## API Payload untuk Create Inventory

### Endpoint: `POST /api/inventory`

**Payload 1:**
```json
{
  "sku": "SKU-001",
  "name": "Laptop Dell Inspiron 15",
  "customer_id": 1,
  "physical_stock": 50,
  "available_stock": 50
}
```

**Payload 2:**
```json
{
  "sku": "SKU-002",
  "name": "Mouse Wireless Logitech",
  "customer_id": 1,
  "physical_stock": 200,
  "available_stock": 200
}
```

**Payload 3:**
```json
{
  "sku": "SKU-003",
  "name": "Keyboard Mechanical RGB",
  "customer_id": 1,
  "physical_stock": 75,
  "available_stock": 75
}
```

**Payload 4:**
```json
{
  "sku": "SKU-004",
  "name": "Monitor LG 24 inch",
  "customer_id": 2,
  "physical_stock": 30,
  "available_stock": 30
}
```

**Payload 5:**
```json
{
  "sku": "SKU-005",
  "name": "Webcam HD 1080p",
  "customer_id": 2,
  "physical_stock": 100,
  "available_stock": 100
}
```

## Menggunakan cURL

```bash
# Pastikan backend sudah running di localhost:8080

# Create Inventory 1
curl -X POST http://localhost:8080/api/inventory \
  -H "Content-Type: application/json" \
  -d '{
    "sku": "SKU-001",
    "name": "Laptop Dell Inspiron 15",
    "customer_id": 1,
    "physical_stock": 50,
    "available_stock": 50
  }'

# Create Inventory 2
curl -X POST http://localhost:8080/api/inventory \
  -H "Content-Type: application/json" \
  -d '{
    "sku": "SKU-002",
    "name": "Mouse Wireless Logitech",
    "customer_id": 1,
    "physical_stock": 200,
    "available_stock": 200
  }'
```

## Menggunakan Postman/Thunder Client

1. **Method:** `POST`
2. **URL:** `http://localhost:8080/api/inventory`
3. **Headers:**
   - `Content-Type: application/json`
4. **Body (raw JSON):**
```json
{
  "sku": "SKU-001",
  "name": "Laptop Dell Inspiron 15",
  "customer_id": 1,
  "physical_stock": 50,
  "available_stock": 50
}
```

## Catatan Penting

1. **Customer ID harus sudah ada** di database sebelum create inventory
2. **SKU harus unique** - jika sudah ada akan error
3. **physical_stock dan available_stock** bisa diisi 0 jika baru create
4. **available_stock** akan otomatis dihitung ulang saat ada stock out transaction

## Quick Setup dengan SQL (Recommended)

Cara tercepat adalah langsung insert via SQL:

```sql
-- 1. Insert customers dulu
INSERT INTO customers (name) VALUES
    ('PT ABC Trading'),
    ('CV XYZ Supplier'),
    ('UD Makmur Jaya'),
    ('PT Sejahtera Bersama'),
    ('CV Barokah Mandiri');

-- 2. Insert inventories
INSERT INTO inventories (sku, name, customer_id, physical_stock, available_stock) VALUES
    ('SKU-001', 'Laptop Dell Inspiron 15', 1, 50, 50),
    ('SKU-002', 'Mouse Wireless Logitech', 1, 200, 200),
    ('SKU-003', 'Keyboard Mechanical RGB', 1, 75, 75),
    ('SKU-004', 'Monitor LG 24 inch', 2, 30, 30),
    ('SKU-005', 'Webcam HD 1080p', 2, 100, 100),
    ('SKU-006', 'Speaker Bluetooth JBL', 2, 60, 60),
    ('SKU-007', 'Printer Canon PIXMA', 3, 25, 25),
    ('SKU-008', 'Scanner Epson V39', 3, 40, 40),
    ('SKU-009', 'Tablet Samsung Galaxy Tab', 3, 35, 35),
    ('SKU-010', 'Smartphone Xiaomi Redmi', 4, 150, 150);
```

File lengkap ada di: `backend/migrations/002_seed_data.sql`
