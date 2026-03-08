-- Seed Data for Smart Inventory System
-- Run this after initial schema migration

-- Insert sample customers
INSERT INTO customers (name, created_at, updated_at) VALUES
    ('PT ABC Trading', NOW(), NOW()),
    ('CV XYZ Supplier', NOW(), NOW()),
    ('UD Makmur Jaya', NOW(), NOW()),
    ('PT Sejahtera Bersama', NOW(), NOW()),
    ('CV Barokah Mandiri', NOW(), NOW())
ON CONFLICT DO NOTHING;

-- Insert sample inventory
INSERT INTO inventories (sku, name, customer_id, physical_stock, available_stock, created_at, updated_at) VALUES
    ('SKU-001', 'Laptop Dell Inspiron 15', 1, 50, 50, NOW(), NOW()),
    ('SKU-002', 'Mouse Wireless Logitech', 1, 200, 200, NOW(), NOW()),
    ('SKU-003', 'Keyboard Mechanical RGB', 1, 75, 75, NOW(), NOW()),
    ('SKU-004', 'Monitor LG 24 inch', 2, 30, 30, NOW(), NOW()),
    ('SKU-005', 'Webcam HD 1080p', 2, 100, 100, NOW(), NOW()),
    ('SKU-006', 'Speaker Bluetooth JBL', 2, 60, 60, NOW(), NOW()),
    ('SKU-007', 'Printer Canon PIXMA', 3, 25, 25, NOW(), NOW()),
    ('SKU-008', 'Scanner Epson V39', 3, 40, 40, NOW(), NOW()),
    ('SKU-009', 'Tablet Samsung Galaxy Tab', 3, 35, 35, NOW(), NOW()),
    ('SKU-010', 'Smartphone Xiaomi Redmi', 4, 150, 150, NOW(), NOW()),
    ('SKU-011', 'Power Bank 20000mAh', 4, 80, 80, NOW(), NOW()),
    ('SKU-012', 'USB Flash Drive 64GB', 4, 300, 300, NOW(), NOW()),
    ('SKU-013', 'External HDD 1TB', 5, 45, 45, NOW(), NOW()),
    ('SKU-014', 'SSD 500GB SATA', 5, 55, 55, NOW(), NOW()),
    ('SKU-015', 'RAM DDR4 8GB', 5, 120, 120, NOW(), NOW())
ON CONFLICT (sku) DO NOTHING;
