-- Migration: Initial Schema
-- Created: 2024
-- Description: Creates initial database schema for Smart Inventory System

-- Customers table
CREATE TABLE IF NOT EXISTS customers (
    id SERIAL PRIMARY KEY,
    name VARCHAR(255) NOT NULL,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    deleted_at TIMESTAMP
);

CREATE INDEX IF NOT EXISTS idx_customers_deleted_at ON customers(deleted_at);

-- Inventory table
CREATE TABLE IF NOT EXISTS inventories (
    id SERIAL PRIMARY KEY,
    sku VARCHAR(255) UNIQUE NOT NULL,
    name VARCHAR(255) NOT NULL,
    customer_id INTEGER NOT NULL,
    physical_stock INTEGER DEFAULT 0 NOT NULL,
    available_stock INTEGER DEFAULT 0 NOT NULL,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    deleted_at TIMESTAMP,
    FOREIGN KEY (customer_id) REFERENCES customers(id)
);

CREATE INDEX IF NOT EXISTS idx_inventories_customer_id ON inventories(customer_id);
CREATE INDEX IF NOT EXISTS idx_inventories_sku ON inventories(sku);
CREATE INDEX IF NOT EXISTS idx_inventories_deleted_at ON inventories(deleted_at);

-- Stock In table
CREATE TABLE IF NOT EXISTS stock_ins (
    id SERIAL PRIMARY KEY,
    inventory_id INTEGER NOT NULL,
    quantity INTEGER NOT NULL,
    status VARCHAR(20) DEFAULT 'CREATED' NOT NULL,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    deleted_at TIMESTAMP,
    FOREIGN KEY (inventory_id) REFERENCES inventories(id)
);

CREATE INDEX IF NOT EXISTS idx_stock_ins_inventory_id ON stock_ins(inventory_id);
CREATE INDEX IF NOT EXISTS idx_stock_ins_deleted_at ON stock_ins(deleted_at);

-- Stock Out table
CREATE TABLE IF NOT EXISTS stock_outs (
    id SERIAL PRIMARY KEY,
    inventory_id INTEGER NOT NULL,
    quantity INTEGER NOT NULL,
    status VARCHAR(20) DEFAULT 'DRAFT' NOT NULL,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    deleted_at TIMESTAMP,
    FOREIGN KEY (inventory_id) REFERENCES inventories(id)
);

CREATE INDEX IF NOT EXISTS idx_stock_outs_inventory_id ON stock_outs(inventory_id);
CREATE INDEX IF NOT EXISTS idx_stock_outs_deleted_at ON stock_outs(deleted_at);

-- Transaction Log table
CREATE TABLE IF NOT EXISTS transaction_logs (
    id SERIAL PRIMARY KEY,
    transaction_type VARCHAR(20) NOT NULL,
    transaction_id INTEGER NOT NULL,
    inventory_id INTEGER NOT NULL,
    old_status VARCHAR(20),
    new_status VARCHAR(20) NOT NULL,
    quantity INTEGER NOT NULL,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (inventory_id) REFERENCES inventories(id)
);

CREATE INDEX IF NOT EXISTS idx_transaction_logs_transaction_type ON transaction_logs(transaction_type);
CREATE INDEX IF NOT EXISTS idx_transaction_logs_transaction_id ON transaction_logs(transaction_id);
CREATE INDEX IF NOT EXISTS idx_transaction_logs_inventory_id ON transaction_logs(inventory_id);

-- Function to update updated_at timestamp
CREATE OR REPLACE FUNCTION update_updated_at_column()
RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = CURRENT_TIMESTAMP;
    RETURN NEW;
END;
$$ language 'plpgsql';

-- Triggers for updated_at
CREATE TRIGGER update_customers_updated_at BEFORE UPDATE ON customers
    FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();

CREATE TRIGGER update_inventories_updated_at BEFORE UPDATE ON inventories
    FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();

CREATE TRIGGER update_stock_ins_updated_at BEFORE UPDATE ON stock_ins
    FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();

CREATE TRIGGER update_stock_outs_updated_at BEFORE UPDATE ON stock_outs
    FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();
