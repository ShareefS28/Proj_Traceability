# STA Traceability Platform

A rubber supply chain traceability system for Sri Trang Agro-Industry, designed to comply with the EU Deforestation Regulation (EUDR). Tracks farms, farmers, vendors, and factories end-to-end with full audit trail, approval workflows, role-based access, and an executive dashboard with geographic visualization.

## Architecture

```
React (SPA) → Go Backend (REST API) → PostgreSQL 16
     ↕                    ↕
httpOnly Cookies    GORM AutoMigrate
     ↕
Leaflet (OpenStreetMap) + Recharts
```

- **Backend:** Go 1.22 + Gin + GORM + PostgreSQL + bcrypt + JWT + RBAC
- **Frontend:** React 18 + TypeScript + Vite + React Router
- **Database:** PostgreSQL 16 (Docker)
- **Auth:** httpOnly cookies (no localStorage), automatic token refresh
- **Maps:** Leaflet + OpenStreetMap tiles (free, no API key required)
- **Charts:** Recharts (MIT, free)
- **i18n:** English + Thai

## Project Structure

```
backend/
├── cmd/server/main.go              # Entry point, DI wiring, route registration
├── internal/
│   ├── config/config.go            # Env-based config
│   ├── domain/                     # Business models, interfaces, errors
│   │   ├── user.go                 # User model (mt_users)
│   │   ├── role.go                 # Role + Permission (mt_roles, enum_permissions)
│   │   ├── session.go              # Session + LoginHistory (txn_sessions, log_login_histories)
│   │   ├── farmer.go               # Farmer model (mt_farmers)
│   │   ├── farm.go                 # Farm model + state machine (mt_farms, lat/lng/polygon)
│   │   ├── farm_event.go           # Farm lifecycle events (txn_farm_events)
│   │   ├── farm_snapshot.go        # Farm version snapshots (log_farm_snapshots)
│   │   ├── approval.go             # Generic approval workflow (txn_approval_requests)
│   │   ├── vendor.go               # Vendor model (mt_vendors)
│   │   ├── factory.go              # Factory model (mt_factories)
│   │   ├── audit.go                # Audit trail (log_audit_trails)
│   │   ├── repository.go           # All repository interfaces
│   │   ├── errors.go               # 9-digit structured error codes
│   │   └── farm_test.go            # State machine unit tests
│   ├── repository/                 # PostgreSQL implementations (GORM)
│   │   ├── user_postgres.go
│   │   ├── session_postgres.go
│   │   ├── role_postgres.go
│   │   ├── farmer_postgres.go
│   │   ├── farm_postgres.go
│   │   ├── vendor_postgres.go
│   │   ├── factory_postgres.go
│   │   ├── audit_postgres.go
│   │   └── farm_lifecycle_postgres.go  # Events, approvals, snapshots repos
│   ├── service/                    # Business logic
│   │   ├── auth.go                 # Authentication + JWT
│   │   ├── auth_test.go            # Auth service tests (14 tests)
│   │   ├── master_data.go          # CRUD + audit + dashboard stats aggregator
│   │   ├── farm_lifecycle.go       # State machine + events + approvals + snapshots
│   │   └── farm_lifecycle_test.go  # Lifecycle service tests (13 tests)
│   └── handler/                    # HTTP handlers + middleware
│       ├── auth.go                 # Login/logout/refresh/user management
│       ├── auth_test.go            # Handler tests (11 tests)
│       ├── middleware.go           # AuthMiddleware + RequirePermission
│       ├── role.go                 # Role/permission handlers
│       ├── master_data.go          # CRUD + dashboard stats endpoint
│       └── farm_lifecycle.go       # Status transitions, events, approvals
├── tests/integration/              # Integration tests (build tag)
├── testdata/seed.sql               # Test fixtures
├── Makefile                        # Test/build commands
└── .env.example

frontend/
├── src/
│   ├── types/
│   │   ├── auth.types.ts           # Auth/user TypeScript interfaces
│   │   └── master.types.ts         # Farm, Farmer, Vendor, Factory, Event, Approval, Snapshot
│   ├── lib/
│   │   ├── api.ts                  # API client (auto-refresh, error handling)
│   │   ├── farmStatus.ts           # State machine transitions (mirrors backend)
│   │   ├── useResource.ts          # Generic list-fetching hook (loading/error/reload)
│   │   ├── usePaginatedResource.ts # Paginated variant (data + meta + page controls)
│   │   └── useFarmDetail.ts        # Farm-detail data hook (farm + events + snapshots + approvals)
│   ├── auth/                       # AuthContext + ProtectedRoute
│   ├── components/                 # Atomic design
│   │   ├── atoms/                  # Button, Input, Select, Badge, Card, Checkbox, Modal, ConfirmDialog
│   │   ├── molecules/              # StatCard, KpiCard, StatusChart, RiskChart, DataTable, PageHeader, RowActions, Pagination, ThaiAddressPicker, Tabs
│   │   ├── organisms/              # Sidebar, Header, ToastProvider, UserForm, RoleForm, FarmerForm, FarmForm, VendorForm, FactoryForm, PermissionEditor, FarmMap, FarmDrawMap, FarmHeaderCard, FarmStatusTransitions, FarmBoundaryEditor, AddFarmEventForm, RecentActivityList
│   │   └── templates/              # DashboardLayout
│   ├── pages/                      # Route-level components
│   │   ├── LoginPage.tsx
│   │   ├── DashboardPage.tsx       # KPIs + map + charts + recent activity
│   │   ├── UsersPage.tsx
│   │   ├── RolesPage.tsx
│   │   ├── FarmersPage.tsx
│   │   ├── FarmsPage.tsx
│   │   ├── FarmDetailPage.tsx      # Status transitions, events, history, approvals
│   │   ├── VendorsPage.tsx
│   │   ├── FactoriesPage.tsx
│   │   └── ApprovalQueuePage.tsx   # Approve/reject/return pending requests
│   ├── i18n/                       # EN + TH translations
│   └── test/                       # Unit tests (Vitest + RTL)
└── .env.example
```

## Quick Start

### 1. Start PostgreSQL

```bash
docker-compose up -d
```

### 2. Run Backend

```bash
cd backend
set JWT_SECRET=my-secret-key
go run ./cmd/server
```

Server runs on `http://localhost:8080`.
On first start you may see "record not found" log lines while the seeder creates roles, permissions, and the admin user. This is normal.

### 3. Run Frontend

```bash
cd frontend
npm install
npm run dev
```

App runs on `http://localhost:3000`.

## Default Admin Account

| Email | Password |
|-------|----------|
| admin@sta.com | admin123 |

## Modules Implemented

### Phase 1: Authentication & RBAC
- Email/password login with httpOnly JWT cookies
- Access token (30min) + refresh token (7 days)
- Role-based access control (admin, reviewer, approver, assessor, viewer)
- Session management (IP binding, idle timeout, max 5 sessions)
- Login history audit

### Phase 2: Central Database Platform
- Master data CRUD: Farmers, Farms, Vendors, Factories
- Auto-generated identifier codes: `FR-YYYY-NNNNNN` for farmers, `FM-YYYY-NNNNNN` for farms (GID), `VN-YYYY-NNNNNN` for vendors, `FC-YYYY-NNNNNN` for factories.
- Thailand geography master data — full official dataset (77 provinces with ISO 3166-2 codes, 930 districts, 7,452 subdistricts with postal codes) sourced from `kongvut/thai-province-data` v2 and seeded on startup. Address on every entity is a single `subdistrict_id` FK; the full chain is preloaded on read.
- Vendor→Factory relation with dropdown selector
- Generic audit trail (records every create/update/delete with before/after values)
- All operations require appropriate RBAC permissions

### Phase 3: Farm Lifecycle Management
- Farm status state machine with enforced transitions
- Approval workflow (sensitive transitions require approval before applying)
- Farm events timeline (status changes, manual events)
- Farm snapshots (auto-versioned history after each change)
- Approval queue for reviewers/approvers

### Phase 3.5: Executive Dashboard
- 6 clickable KPI cards: All Farms, Active Rubber, Pending Verification, High Risk, Non-Rubber, Pending Approvals
- Leaflet map with farm locations (colored by status) using free OpenStreetMap tiles
- Donut chart (farms by status) and bar chart (farms by risk level) via Recharts
- Recent activity feed (last 10 farm events)
- Farm geometry: `latitude`, `longitude`, and `polygon` (GeoJSON text) fields on `mt_farms`

## Farm Lifecycle State Machine

```
Draft → Pending Verification → Approved* → Active
Active → Young Rubber / Mature Rubber / Non-Rubber / Suspended
Young Rubber → Mature Rubber / Suspended
Mature Rubber → Active / Suspended / Non-Rubber
Suspended → Active
Non-Rubber → Archived*

* = Requires approval workflow
```

## API Endpoints

### Authentication
| Method | Path | Auth | Description |
|--------|------|------|-------------|
| POST | /auth/login | No | Login, sets cookies |
| POST | /auth/refresh | Cookie | Refresh access token |
| GET | /api/me | Cookie | Current user info |
| POST | /api/logout | Cookie | Logout, clears cookies |

### Dashboard
| Method | Path | Permission | Description |
|--------|------|-----------|-------------|
| GET | /api/dashboard/stats | Any authenticated user | Aggregated KPIs, chart data, map points, recent events |

### Geography (reference data for the address picker)
| Method | Path | Permission | Description |
|--------|------|-----------|-------------|
| GET | /api/countries | Any authenticated user | List countries (ISO 3166-1) |
| GET | /api/provinces?country_id=X | Any authenticated user | Provinces for a country (ISO 3166-2) |
| GET | /api/districts?province_id=Y | Any authenticated user | Districts for a province |
| GET | /api/subdistricts?district_id=Z | Any authenticated user | Subdistricts + postal codes for a district |

### User & Role Management
| Method | Path | Permission | Description |
|--------|------|-----------|-------------|
| GET | /api/users | users:read | List users |
| POST | /api/users | users:create | Create user |
| PUT | /api/users/:email | users:update | Update user role |
| DELETE | /api/users/:email | users:delete | Delete user |
| GET | /api/roles | roles:read | List roles + permissions |
| POST | /api/roles | roles:create | Create role |
| PUT | /api/roles/:id/permissions | roles:update | Update role permissions |
| DELETE | /api/roles/:id | roles:delete | Delete role |

### Master Data
| Method | Path | Permission | Description |
|--------|------|-----------|-------------|
| GET/POST | /api/farmers | farm_lifecycle:read/create | List/create farmers |
| GET/PUT/DELETE | /api/farmers/:id | farm_lifecycle:* | Get/update/delete farmer |
| GET/POST | /api/farms | farm_lifecycle:read/create | List/create farms (with lat/lng/polygon) |
| GET/PUT/DELETE | /api/farms/:id | farm_lifecycle:* | Get/update/delete farm |
| GET/POST | /api/vendors | traceability:read/create | List/create vendors |
| GET/PUT/DELETE | /api/vendors/:id | traceability:* | Get/update/delete vendor |
| GET/POST | /api/factories | settings:read/create | List/create factories |
| GET/PUT/DELETE | /api/factories/:id | settings:* | Get/update/delete factory |

### Farm Lifecycle
| Method | Path | Permission | Description |
|--------|------|-----------|-------------|
| POST | /api/farms/:id/status | farm_lifecycle:update | Request status change |
| GET | /api/farms/:id/events | farm_lifecycle:read | List farm events |
| POST | /api/farms/:id/events | farm_lifecycle:update | Add manual event |
| GET | /api/farms/:id/snapshots | farm_lifecycle:read | List farm snapshots |
| GET | /api/farms/:id/approvals | farm_lifecycle:read | Farm approval history |
| GET | /api/approvals?status= | farm_lifecycle:read | Approval queue |
| POST | /api/approvals/:id/review | farm_lifecycle:approve | Approve/reject/return |

### Audit
| Method | Path | Permission | Description |
|--------|------|-----------|-------------|
| GET | /api/audit?table=X&record_id=Y | settings:read | Audit trail for a record |

## API Response Format

```json
// Success
{ "data": { ... } }

// Paginated list (GET /api/farmers, /farms, /vendors, /factories, /approvals)
// Query params: ?page=1&per_page=20 (defaults; per_page capped at 100)
{
  "data": [ ... ],
  "meta": { "total": 142, "page": 1, "per_page": 20, "total_pages": 8 }
}

// Error (9-digit code: XXXYYYZZZ = HTTP status + table + detail)
{ "error": { "code": "401001001", "message": "invalid email or password" } }

// Status change requiring approval (HTTP 202)
{ "data": { "id": 1, "status": "pending", ... }, "message": "approval_required" }
```

## Dashboard Data Shape

`GET /api/dashboard/stats` returns aggregated data in a single call:

```json
{
  "data": {
    "total_farms": 142,
    "active_rubber": 89,
    "pending_verification": 23,
    "high_risk": 8,
    "non_rubber": 12,
    "pending_approvals": 5,
    "by_status": { "draft": 10, "active": 50, "pending_verification": 23 },
    "by_risk": { "low": 80, "medium": 40, "high": 8 },
    "recent_events": [ ... last 10 events ... ],
    "farms_with_coords": [
      { "id": 1, "gid": "F-001", "latitude": 8.5, "longitude": 99.1, "status": "active", "risk_level": "low" }
    ]
  }
}
```

## Testing

```bash
cd backend

# Run all unit tests (fast, no DB needed)
make test-unit

# Run with verbose output
make test-verbose

# Generate coverage report
make test-coverage

# Run integration tests (requires Docker PostgreSQL)
make test-integration
```

```bash
cd frontend

# Run all unit tests
npm test

# Run in watch mode
npm run test:watch

# Run with coverage
npm run test:coverage
```

**Current test count: ~52 tests (backend 40 + frontend 12).**

## Environment Variables

| Variable | Required | Default | Description |
|----------|----------|---------|-------------|
| JWT_SECRET | Yes | — | Secret key for JWT signing |
| DATABASE_URL | No | localhost postgres | PostgreSQL connection string |
| FRONTEND_URL | No | http://localhost:3000 | CORS allowed origin |
| PORT | No | 8080 | Server port |
| ADMIN_EMAIL | No | admin@sta.com | Seeded admin email |
| ADMIN_PASSWORD | No | admin123 | Seeded admin password |

## Roles (RBAC)

| Role | Description |
|------|-------------|
| admin | Full system access (wildcard `*:*`) |
| viewer | Read-only access to all modules |
| reviewer | Read access to farm lifecycle, risk, traceability |
| approver | Read + approve on farm lifecycle, risk, traceability |
| assessor | Create/read/update on risk assessment |

## Permission Modules

| Module | Controls |
|--------|----------|
| users | User management |
| roles | Role/permission management |
| farm_lifecycle | Farmers, farms, events, approvals |
| risk_assessment | Risk scoring and mitigation |
| yield_quota | Yield/quota management |
| traceability | Vendors, end-to-end traceability |
| due_diligence | EUDR due diligence documents |
| settings | Factories, system configuration |
| sessions | Session management |

## Notes on Farm Geometry

Polygon shapes are currently stored as **GeoJSON text** in `mt_farms.polygon` — this works for storage, transmission, and drawing on Leaflet.

Spatial queries (overlap detection, area calc from polygon, geo-indexed lookups) require **PostGIS**. Plan is to migrate to a `geometry` column when Phase 4 (GIS Verification / Deforestation checks) is implemented — the GeoJSON data stays valid, only the column type changes.
