# Smart Inventory Core System

A full-stack inventory management system built with Go (Gin + GORM) and React (Vite + Zustand), implementing Stock In, Stock Out, Inventory management, and Transaction Reports with proper state transitions and two-phase commitment for stock allocation.

## Tech Stack

### Backend
- **Go 1.24** - Programming language
- **Gin Framework v1.10.0** - HTTP web framework
- **GORM v1.25.12** - ORM for database operations
- **PostgreSQL** - Database
- **godotenv v1.5.1** - Environment variable management

### Frontend
- **Node.js 24.12** - Runtime
- **React 18.3.1** - UI framework
- **Vite 5.4.0** - Build tool
- **TypeScript 5.6.3** - Type safety
- **Zustand 5.0.2** - State management
- **Axios 1.7.7** - HTTP client
- **React Router 6.28.0** - Routing

## Features

### Stock In (Barang Masuk)
- Status workflow: CREATED → IN_PROGRESS → DONE
- Cancellation only allowed if status is not DONE
- Physical stock increases only when status becomes DONE
- All status changes are logged to transaction_log table

### Inventory (Cek Stok)
- List inventory with filters (Name, SKU, Customer)
- Stock Adjustment feature (edit physical stock)
- Real-time calculation of Available Stock (Physical Stock - Reserved Stock)
- Displays both Physical Stock and Available Stock

### Stock Out (Barang Keluar)
- Two-Phase Commitment:
  - **Phase 1 (Allocation)**: Creates DRAFT reservation, reduces available_stock
  - **Phase 2 (Execution)**: Converts DRAFT → IN_PROGRESS → DONE, reduces physical_stock
- Rollback logic: If cancelled in IN_PROGRESS, restores available_stock
- Stock validation before allocation

### Reports
- Stock In transaction report (only DONE transactions)
- Stock Out transaction report (only DONE transactions)
- Detailed transaction information

## Project Structure

```
.
├── backend/
│   ├── cmd/
│   │   └── server/
│   │       └── main.go
│   ├── internal/
│   │   ├── config/
│   │   ├── database/
│   │   ├── models/
│   │   ├── repositories/
│   │   ├── services/
│   │   ├── handlers/
│   │   └── routes/
│   ├── pkg/
│   │   └── middleware/
│   └── go.mod
├── frontend/
│   ├── src/
│   │   ├── components/
│   │   ├── stores/
│   │   ├── services/
│   │   ├── types/
│   │   ├── App.tsx
│   │   └── main.tsx
│   ├── package.json
│   └── vite.config.ts
└── README.md
```

## Quick Start

**Untuk setup pertama kali, lihat [SETUP.md](SETUP.md) untuk panduan lengkap step-by-step.**

### Quick Commands

```bash
# Backend (Terminal 1)
cd backend
go mod download
go run cmd/server/main.go

# Frontend (Terminal 2)
cd frontend
npm install
npm run dev
```

## Setup Instructions

### Prerequisites
- Go 1.24 or higher
- Node.js 24.12 or higher
- PostgreSQL 12 or higher
- npm or yarn

### Backend Setup

1. Navigate to backend directory:
```bash
cd backend
```

2. Install dependencies:
```bash
go mod download
```

3. Create `.env` file (copy from `.env.example`):
```bash
DB_HOST=localhost
DB_USER=postgres
DB_PASSWORD=postgres
DB_NAME=smart_inventory
DB_PORT=5432
SERVER_PORT=8080
GIN_MODE=debug
```

4. Create PostgreSQL database:
```sql
CREATE DATABASE smart_inventory;
```

5. **Database Migration:**

   **Opsi A - AutoMigrate (Default, untuk Development):**
   - Migration otomatis berjalan saat server start
   - Tidak perlu action manual
   
   **Opsi B - Manual SQL Migration (Disarankan untuk Production):**
   ```bash
   # Jalankan migration SQL
   psql -U postgres -d smart_inventory -f migrations/001_initial_schema.sql
   
   # Atau jika menggunakan golang-migrate:
   migrate -path ./migrations -database "postgres://postgres:postgres@localhost:5432/smart_inventory?sslmode=disable" up
   ```
   
   **Note:** Jika menggunakan manual migration, comment bagian AutoMigrate di `backend/internal/database/postgres.go`

6. Run the server:
```bash
go run cmd/server/main.go
```

The backend server will start on `http://localhost:8080`

### Frontend Setup

1. Navigate to frontend directory:
```bash
cd frontend
```

2. Install dependencies:
```bash
npm install
```

3. Start development server:
```bash
npm run dev
```

The frontend will start on `http://localhost:3000`

## API Endpoints

### Inventory
- `GET /api/inventory` - List inventory with filters (name, sku, customer_id)
- `GET /api/inventory/:id` - Get inventory detail
- `PUT /api/inventory/:id/adjust` - Adjust stock

### Stock In
- `GET /api/stock-in` - List all stock in transactions
- `GET /api/stock-in/:id` - Get stock in detail
- `POST /api/stock-in` - Create stock in transaction
- `PUT /api/stock-in/:id/status` - Update stock in status
- `DELETE /api/stock-in/:id` - Cancel stock in transaction

### Stock Out
- `GET /api/stock-out` - List all stock out transactions
- `GET /api/stock-out/:id` - Get stock out detail
- `POST /api/stock-out` - Create stock out transaction (DRAFT allocation)
- `PUT /api/stock-out/:id/status` - Update stock out status
- `DELETE /api/stock-out/:id` - Cancel stock out transaction

### Reports
- `GET /api/reports/stock-in` - Get stock in report (DONE transactions only)
- `GET /api/reports/stock-out` - Get stock out report (DONE transactions only)

## Architecture

### Backend Architecture
The backend follows Clean Architecture principles with clear separation of concerns:

1. **Models**: GORM models representing database entities
2. **Repositories**: Data access layer with GORM operations
3. **Services**: Business logic layer with transaction handling
4. **Handlers**: HTTP request handlers using Gin framework
5. **Routes**: API route definitions

### Frontend Architecture
The frontend uses a component-based architecture with state management:

1. **Components**: React components organized by feature
2. **Stores**: Zustand stores for state management
3. **Services**: API service layer with Axios
4. **Types**: TypeScript type definitions

### Database Schema

- **customers**: Customer master data
- **inventory**: Master inventory table with physical_stock and available_stock
- **stock_in**: Stock In transactions with status (CREATED, IN_PROGRESS, DONE, CANCELLED)
- **stock_out**: Stock Out transactions with status (DRAFT, IN_PROGRESS, DONE, CANCELLED)
- **transaction_log**: Audit log for all status changes

## Key Implementation Details

### Stock Calculation
- **Physical Stock**: Total stock in warehouse
- **Available Stock**: Physical Stock - (sum of DRAFT + IN_PROGRESS stock_out quantities)

### Transaction Safety
- All stock updates are wrapped in GORM transactions
- Database transactions ensure atomicity
- Proper error handling and rollback mechanisms

### Status Management
- Enforced valid status transitions
- Status changes are logged to transaction_log
- Cancellation rules enforced (cannot cancel DONE transactions)

## Development

### Running Tests
```bash
# Backend tests
cd backend
go test ./...

# Frontend tests (if configured)
cd frontend
npm test
```

### Building for Production
```bash
# Backend
cd backend
go build -o bin/server cmd/server/main.go

# Frontend
cd frontend
npm run build
```

## License

This project is created for technical assessment purposes.
