# Project Conventions

## Database Naming Conventions

### Table Prefixes

| Prefix | Usage | Example |
|--------|-------|---------|
| `mt_` | Master table (core reference data) | `mt_users`, `mt_roles`, `mt_farms` |
| `txn_` | Transaction table (operational data) | `txn_sessions`, `txn_farm_events` |
| `log_` | Log/history table (audit, tracking) | `log_login_histories`, `log_audit_trails` |
| `enum_` | Enumerable table (fixed lookup values) | `enum_permissions` |
| `vw_` | View (database view) | `vw_user_summary` |
| `tmp_` | Temporary table | `tmp_import_batch` |

### Constraint & Index Prefixes

| Prefix | Usage | Example |
|--------|-------|---------|
| `pk_` | Primary key | `pk_users_id` |
| `fk_` | Foreign key index | `fk_users_role_id`, `fk_farms_farmer_id` |
| `idx_` | Index | `idx_users_email`, `idx_farms_gid` |

### Function & Trigger Prefixes

| Prefix | Usage | Example |
|--------|-------|---------|
| `fn_` | Function | `fn_calculate_risk_score` |
| `sp_` | Stored procedure | `sp_cleanup_expired_sessions` |
| `tg_` | Trigger function | `tg_update_timestamp` |
| `trg_` | Trigger on table (`trg_<table>_<tg>`) | `trg_mt_users_tg_update_timestamp` |

### Current Tables

| Table | Type | Description |
|-------|------|-------------|
| `mt_users` | Master | User accounts |
| `mt_roles` | Master | Role definitions |
| `mt_role_permissions` | Master | Role ↔ Permission join table |
| `enum_permissions` | Enum | Module:action permission entries |
| `txn_sessions` | Transaction | Active user sessions |
| `log_login_histories` | Log | Login attempt audit trail |
| `mt_farmers` | Master | Farmer (เกษตรกร) records |
| `mt_farms` | Master | Farm records with lifecycle status, `latitude`, `longitude`, `polygon` (GeoJSON text) |
| `mt_vendors` | Master | Raw material vendor records |
| `mt_factories` | Master | Factory/plant records |
| `log_audit_trails` | Log | Generic audit trail for all entity changes |
| `txn_farm_events` | Transaction | Farm lifecycle events timeline |
| `txn_approval_requests` | Transaction | Generic approval workflow requests |
| `log_farm_snapshots` | Log | Versioned point-in-time farm data |
| `mt_countries` | Master | Countries (ISO 3166-1 codes) — seeded on startup |
| `mt_provinces` | Master | Provinces / states with ISO 3166-2 codes (`TH-10` etc.) — seeded on startup |
| `mt_districts` | Master | Districts (Thai "amphoe" / 4-digit MOI code) — seeded on startup |
| `mt_subdistricts` | Master | Subdistricts (Thai "tambon" / 6-digit MOI code) with `postal_code` — seeded on startup |

### Farm Geometry Fields

`mt_farms` has three geometry-related columns:

- `latitude` (`FLOAT`, nullable) — farm centroid latitude in decimal degrees
- `longitude` (`FLOAT`, nullable) — farm centroid longitude in decimal degrees
- `polygon` (`TEXT`, nullable) — full boundary as **GeoJSON string** e.g. `{"type":"Polygon","coordinates":[[...]]}`

**Current storage:** plain text (GeoJSON). Fine for storage, transmission, and drawing on Leaflet.

**Future migration:** For spatial queries (overlap, geo-indexing, area calc), a Phase 4 migration will introduce a PostGIS `geometry` column. The GeoJSON payload remains valid data; only the column type changes.

---

## Backend Architecture

### Tech Stack
- Go 1.22 + Gin + GORM + PostgreSQL 16
- JWT (httpOnly cookies) + bcrypt + RBAC
- Table-driven tests with interface-based mocking

### Layer Structure

```
backend/
├── cmd/server/main.go            # Entry point, DI wiring, seed, routes
├── internal/
│   ├── config/                   # Environment-based configuration
│   ├── domain/                   # Business models, interfaces, errors, state machine
│   │   ├── user.go               # mt_users
│   │   ├── role.go               # mt_roles + enum_permissions + RBAC logic
│   │   ├── session.go            # txn_sessions + log_login_histories
│   │   ├── farmer.go             # mt_farmers
│   │   ├── farm.go               # mt_farms + state machine (CanTransition, AllowedTransitions)
│   │   ├── farm_event.go         # txn_farm_events + event type constants
│   │   ├── farm_snapshot.go      # log_farm_snapshots
│   │   ├── approval.go           # txn_approval_requests (generic engine)
│   │   ├── vendor.go             # mt_vendors
│   │   ├── factory.go            # mt_factories
│   │   ├── audit.go              # log_audit_trails
│   │   ├── repository.go         # All repository interfaces
│   │   ├── errors.go             # 9-digit error codes + table constants
│   │   └── farm_test.go          # State machine unit tests
│   ├── repository/               # PostgreSQL implementations (GORM)
│   ├── service/                  # Business logic
│   │   ├── auth.go               # Login, JWT, session validation
│   │   ├── master_data.go        # CRUD + audit + DashboardStats aggregator
│   │   ├── farm_lifecycle.go     # State transitions, events, approvals, snapshots
│   │   ├── auth_test.go          # 14 tests
│   │   └── farm_lifecycle_test.go # 13 tests (mock-based)
│   └── handler/                  # HTTP handlers + middleware (Gin)
│       ├── auth.go               # Login/logout/refresh/users
│       ├── middleware.go         # AuthMiddleware + RequirePermission
│       ├── role.go               # Role CRUD
│       ├── master_data.go        # Entity CRUD + audit + dashboard stats endpoint
│       └── farm_lifecycle.go     # Status transitions, events, approvals
├── tests/integration/            # Integration tests (build tag)
└── testdata/                     # Test fixtures
```

### Patterns

- **Repository Pattern**: Interfaces in `domain/repository.go`, implementations in `repository/`
- **Dependency Injection**: Constructor functions (`New*`) wired in `main.go`
- **Table naming**: Every model has a `TableName()` method returning the convention-prefixed name
- **Error codes**: 9-digit format `XXXYYYZZZ` (HTTP status + table constant + detail)
- **Auth**: httpOnly cookies, access token (30min) + refresh token (7 days)
- **State Machine**: Transition rules as a map in `domain/farm.go`, validated in service before applying
- **Approval Workflow**: Generic `txn_approval_requests` table; sensitive transitions create pending requests; only applies after explicit approval action
- **Audit Trail**: Every create/update/delete logs old→new JSON in `log_audit_trails`
- **Testing**: Table-driven tests (`t.Run`), interface-based mocking, no external dependencies for unit tests
- **Aggregated endpoints**: For dashboards and other multi-entity views, return one composite object from a single endpoint (e.g. `GET /api/dashboard/stats`) rather than requiring the frontend to make N calls
- **Pagination on list endpoints**: All entity list endpoints (`GET /api/farmers`, `/farms`, `/vendors`, `/factories`, `/approvals`) accept `?page=X&per_page=Y` and return `{data: [...], meta: {total, page, per_page, total_pages}}`. Defaults: page=1, per_page=20, max_per_page=100. Enforced via `domain.PageQuery` + `domain.NormalizePageQuery` + `domain.NewPageMeta` helpers in `domain/pagination.go`. Each repository has a `ListPaginated(ctx, PageQuery)` method that runs a `COUNT(*)` and a `LIMIT/OFFSET` query on the same base scope. Handlers use the shared `parsePageQuery(c)` helper.
- **Auto-generated identifier codes**: Entities that need a public/human-readable identifier are given an auto-generated code by the service on create, using a `{PREFIX}-{YEAR}-{6-digit-sequence}` pattern:

  | Entity | Prefix | Example |
  |--------|--------|---------|
  | Farmer | `FR-` | `FR-2026-000001` |
  | Farm (GID) | `FM-` | `FM-2026-000001` |
  | Vendor | `VN-` | `VN-2026-000001` |
  | Factory | `FC-` | `FC-2026-000001` |

  Implementation: each repository has a `CountByCodePrefix(ctx, prefix)` method (or `CountByGIDPrefix` for Farm since its column is called `gid`), the service composes `PREFIX-YEAR-` and asks for the count, formats `%06d` for the next number. The `Create*Request` DTO does NOT include the code — the backend is the single source of truth. The Farm entity's GID column is kept for backward compatibility with the "Geometry ID from GIS" concept, but is now system-issued like the other codes.

- **Geography master data (multi-country ready)**: Country → Province → District → Subdistrict is a normalized 4-table hierarchy (`mt_countries`, `mt_provinces`, `mt_districts`, `mt_subdistricts`). Countries carry ISO 3166-1 alpha-2/alpha-3/numeric codes; provinces carry ISO 3166-2 codes (`TH-10`); districts and subdistricts use the official Thai MOI 4-digit / 6-digit codes as their primary keys. Postal code lives on the subdistrict. Entity address is stored as a single `subdistrict_id` FK — the province/district/postal chain is denormalized by GORM `Preload("Subdistrict.District.Province")` on read. Seed data is embedded via `//go:embed` in `backend/internal/service/geodata/*.json` and loaded once on startup by `GeographySeeder` — no-op if the table already has rows. Reference endpoints (`GET /api/countries`, `/provinces?country_id=`, `/districts?province_id=`, `/subdistricts?district_id=`) are open to any authenticated user, no permission gating.

---

## Error Codes

Every backend error carries a 9-digit code in the format `XXXYYYZZZ` where:

- `XXX` = HTTP status (400, 401, 403, 404, 409, 500)
- `YYY` = 3-digit table constant (see below)
- `ZZZ` = 3-digit detail within that table

All errors are declared as `AppError` variables in `backend/internal/domain/errors.go`. Handlers must never construct 9-digit codes inline — always use a declared variable via `handleErr(c, domain.ErrX)`.

Every declared code also has an EN + TH translation in `frontend/src/i18n/en.ts` and `th.ts` keyed as `error.<9-digit>`, so the frontend `useToast` displays the localized message.

### Table constants

| Table | ID | Description |
|-------|----|--------------|
| Common (system) | 0 | Generic errors not tied to a specific entity |
| User | 1 | User accounts, authentication |
| Session | 2 | Active sessions |
| Role | 3 | Role definitions |
| Permission | 4 | (reserved — currently unused) |
| Farmer | 5 | Farmer records |
| Farm | 6 | Farm records + lifecycle |
| Vendor | 7 | Vendor records |
| Factory | 8 | Factory records |
| Approval | 9 | Approval requests |
| Country | 10 | Countries (ISO 3166-1) |
| Province | 11 | Provinces (ISO 3166-2) |
| District | 12 | Districts (Thai MOI 4-digit) |
| Subdistrict | 13 | Subdistricts (Thai MOI 6-digit) |

### Full code inventory

| Code | Variable | Meaning |
|------|----------|---------|
| 400000001 | `ErrInvalidID` | Invalid path id |
| 400000002 | `ErrMissingQueryParam` | Required query parameter missing |
| 500000001 | `ErrInternal` | Uncaught server error (fallback) |
| 401001001 | `ErrInvalidCredentials` | Invalid email or password |
| 404001002 | `ErrUserNotFound` | User not found |
| 409001003 | `ErrUserAlreadyExists` | User already exists |
| 401001004 | `ErrTokenMissing` | Missing or invalid token |
| 401001005 | `ErrTokenInvalid` | Token invalid or expired |
| 403001006 | `ErrForbidden` | Insufficient permissions |
| 400001007 | `ErrBadRequest` | Invalid user request body |
| 403002001 | `ErrSessionLimitReached` | Max 5 sessions |
| 401002002 | `ErrSessionExpired` | Session expired |
| 401002003 | `ErrSessionIPMismatch` | Session IP mismatch |
| 401002004 | `ErrSessionNotFound` | Session not found |
| 404003001 | `ErrRoleNotFound` | Role not found |
| 409003002 | `ErrRoleAlreadyExists` | Role already exists |
| 409003003 | `ErrRoleInUse` | Role assigned to users, can't delete |
| 400005001 | `ErrInvalidFarmerRequest` | Invalid farmer request body |
| 404005001 | `ErrFarmerNotFound` | Farmer not found |
| 409005002 | `ErrFarmerAlreadyExists` | Farmer with citizen ID exists |
| 400006001 | `ErrInvalidFarmRequest` | Invalid farm request body |
| 400006003 | `ErrInvalidTransition` | Invalid farm status transition |
| 400006004 | `ErrInvalidFarmID` | Invalid farm id |
| 400006005 | `ErrInvalidFarmStatusReq` | Invalid status change request |
| 400006006 | `ErrInvalidFarmEventReq` | Invalid farm event request |
| 404006001 | `ErrFarmNotFound` | Farm not found |
| 409006002 | `ErrFarmGIDExists` | Farm with GID exists |
| 400007001 | `ErrInvalidVendorRequest` | Invalid vendor request body |
| 404007001 | `ErrVendorNotFound` | Vendor not found |
| 409007002 | `ErrVendorCodeExists` | Vendor code exists |
| 400008001 | `ErrInvalidFactoryRequest` | Invalid factory request body |
| 404008001 | `ErrFactoryNotFound` | Factory not found |
| 409008002 | `ErrFactoryCodeExists` | Factory code exists |
| 400009003 | `ErrInvalidAction` | Invalid approval action |
| 400009004 | `ErrInvalidApprovalID` | Invalid approval id |
| 400009005 | `ErrInvalidApprovalRequest` | Invalid approval review request |
| 404009001 | `ErrApprovalNotFound` | Approval request not found |
| 409009002 | `ErrApprovalNotPending` | Approval not pending |

### Adding a new error

1. Add a `Table*` constant in `errors.go` (if it's a new entity)
2. Declare an `AppError` var: `NewAppError(httpStatus, TableX, detail, "message")`
3. Use it in the handler via `handleErr(c, domain.ErrX)` — never inline the 9-digit code
4. Add `error.<9-digit>` translation to both `en.ts` and `th.ts`
5. Update the table above

---

## Frontend Architecture

### Tech Stack
- React 18 + TypeScript + Vite + React Router v6
- Vitest + React Testing Library
- **Leaflet** (`react-leaflet@4` + `leaflet`) — free maps with OpenStreetMap tiles
- **Leaflet-Geoman** (`@geoman-io/leaflet-geoman-free`) — MIT, actively maintained polygon draw/edit/delete controls (replaced the unmaintained `leaflet-draw` after it was found to auto-close polygons at 3 vertices on modern desktop browsers)
- **Recharts** — free MIT-licensed charts (donut, bar, etc.)
- i18n: English + Thai

### Atomic Design

Components are organized following Atomic Design methodology:

```
frontend/src/
├── components/
│   ├── atoms/                # Smallest UI building blocks
│   │   ├── Button.tsx
│   │   ├── Input.tsx
│   │   ├── Select.tsx
│   │   ├── Badge.tsx
│   │   ├── Card.tsx
│   │   ├── Checkbox.tsx
│   │   ├── InlineSelect.tsx
│   │   ├── Modal.tsx         # Popup card with overlay, escape key, scroll lock, responsive size prop (sm/md/lg/xl)
│   │   └── ConfirmDialog.tsx # Confirm-action dialog (Modal wrapper, danger variant)
│   ├── molecules/            # Combinations of atoms (typically self-contained widgets)
│   │   ├── StatCard.tsx      # Icon + value + label
│   │   ├── KpiCard.tsx       # Clickable stat card with colored left border
│   │   ├── StatusChart.tsx   # Donut PieChart of a Record<string, number>
│   │   ├── RiskChart.tsx     # BarChart of risk levels with color-coded bars
│   │   ├── DataTable.tsx     # Generic list table (columns config + rows + loading/empty state)
│   │   ├── PageHeader.tsx    # Subtitle + action slot row (top of every list page)
│   │   ├── RowActions.tsx    # Compact edit/delete buttons for table rows (stops propagation)
│   │   ├── Pagination.tsx    # Prev/Next + page indicator + rows-per-page selector (used by DataTable)
│   │   ├── ThaiAddressPicker.tsx # Cascading Country→Province→District→Subdistrict + postal readout
│   │   └── Tabs.tsx          # Horizontal tab bar with active-underline indicator
│   ├── organisms/            # Complex UI sections with business logic or 3rd-party integration
│   │   ├── Sidebar.tsx       # Navigation with permission-gated items
│   │   ├── Header.tsx
│   │   ├── ToastProvider.tsx # Toast overlay + context provider (used at app root)
│   │   ├── UserForm.tsx      # Create user (role edit is inline on UsersPage)
│   │   ├── RoleForm.tsx      # Create role (permissions edited by PermissionEditor)
│   │   ├── FarmerForm.tsx    # Create or edit farmer (optional `initial` prop)
│   │   ├── FarmForm.tsx      # Create or edit farm (with FarmDrawMap for polygon)
│   │   ├── VendorForm.tsx    # Create or edit vendor
│   │   ├── FactoryForm.tsx   # Create or edit factory
│   │   ├── PermissionEditor.tsx
│   │   ├── FarmMap.tsx       # Leaflet map with CircleMarkers colored by status
│   │   ├── FarmDrawMap.tsx   # Interactive draw/edit map for farm polygon (leaflet-geoman); emits centroid + geodesic area_rai on every change
│   │   ├── FarmHeaderCard.tsx        # Farm-detail header: fields grid + Edit/Delete
│   │   ├── FarmStatusTransitions.tsx # Status transition buttons + change-status modal
│   │   ├── AddFarmEventForm.tsx      # Manual event creation form (event type + description)
│   │   ├── FarmBoundaryEditor.tsx    # Polygon view + edit/save/cancel around FarmDrawMap
│   │   └── RecentActivityList.tsx  # Event feed with type badge + actor + timestamp
│   └── templates/            # Page layout structures
│       └── DashboardLayout.tsx
├── pages/                    # Route-level components (thin composition, data fetching)
│   ├── LoginPage.tsx
│   ├── DashboardPage.tsx     # KPIs + FarmMap + charts + RecentActivityList
│   ├── UsersPage.tsx
│   ├── RolesPage.tsx
│   ├── FarmersPage.tsx
│   ├── FarmsPage.tsx
│   ├── FarmDetailPage.tsx    # Status transitions, event timeline, snapshots, approvals
│   ├── VendorsPage.tsx
│   ├── FactoriesPage.tsx
│   └── ApprovalQueuePage.tsx # Approve/reject/return pending requests
├── auth/                     # AuthContext (useAuth) + ProtectedRoute
├── lib/
│   ├── api.ts               # API client (auto-refresh, error class)
│   ├── farmStatus.ts        # Frontend state machine (mirrors backend transitions)
│   ├── useResource.ts       # Generic list-fetching hook (loading/error/reload)
│   ├── usePaginatedResource.ts # Paginated variant returning {data, meta, page, perPage, setPage, setPerPage, reload}
│   ├── useFarmDetail.ts     # Loads farm + events + snapshots + approvals in parallel
│   └── useToast.ts          # Toast context + hook (paired with ToastProvider organism)
├── types/
│   ├── auth.types.ts        # User, Role, Permission interfaces
│   └── master.types.ts      # Farmer, Farm, Vendor, Factory, Event, Approval, Snapshot
├── i18n/                     # EN + TH translations (as const objects — keys must match)
└── test/                     # Unit tests (Vitest + RTL)
```

### Atomic Design Levels

| Level | Rule | Example |
|-------|------|---------|
| **Atoms** | Single-purpose, no business logic, accepts props only | `Button`, `Input`, `Badge`, `Modal`, `ConfirmDialog` |
| **Molecules** | Combine 2+ atoms or wrap a 3rd-party display component with a title + data-only props | `StatCard`, `KpiCard`, `StatusChart`, `RiskChart`, `DataTable`, `PageHeader`, `RowActions`, `Pagination`, `ThaiAddressPicker`, `Tabs` |
| **Organisms** | Complex sections with business logic, forms, or 3rd-party integration requiring imports beyond a simple wrap | `Sidebar`, `FarmerForm`, `FarmForm`, `FarmMap`, `FarmDrawMap`, `FarmHeaderCard`, `FarmStatusTransitions`, `FarmBoundaryEditor`, `AddFarmEventForm`, `RecentActivityList` |
| **Templates** | Page layouts with slot areas (no data fetching) | `DashboardLayout` |
| **Pages** | Route components — fetch data, compose organisms/molecules; keep thin (<100 lines when possible) | `DashboardPage` (95 lines), `FarmDetailPage` |

### Frontend Patterns

- **Thin pages, fat components** — pages fetch data and compose atomic pieces; visual/business logic lives in molecules/organisms
- **Context provider split** — when a piece of state needs to be app-wide (toast, auth, i18n), split it into two files: the **hook + context definition in `lib/useX.ts`** and the **provider component in `organisms/XProvider.tsx`**. Never leave provider files at `components/` root.
- **List pages use the shared pattern**: `useResource<T>('/api/...')` for data + `<PageHeader subtitle action>` for the top row + `<DataTable columns rows rowKey>` for the list. This keeps every list page under ~100 lines even with edit + delete actions
- **Paginated list pages** use `usePaginatedResource<T>('/api/...')` instead of `useResource`, and pass the returned `{meta, page, perPage, setPage, setPerPage}` into `<DataTable pagination={...}>`. The DataTable renders the `Pagination` molecule inside its Card. Use this for every entity list endpoint; keep `useResource` only for small fixed collections (e.g. loading roles for a dropdown)
- **Detail pages compose section organisms** — for pages with multiple sections (like `FarmDetailPage`), each section is its own organism (`FarmHeaderCard`, `FarmStatusTransitions`, `FarmBoundaryEditor`), the tab bar is the `Tabs` molecule, tab contents are `DataTable`s, and data loading lives in a page-specific hook (e.g. `useFarmDetail`). The page itself stays under ~160 lines.
- **`useResource<T>` hook** — encapsulates GET-list + loading + error + reload. Surfaces errors via toast; never silently swallows
- **`DataTable` columns config** — each column is `{ key, header, render(row) }`, so styling stays consistent and Cell content is fully custom
- **Unified create + edit forms** — every entity has ONE form organism (e.g. `FarmerForm`) that accepts an optional `initial` prop. Without it: POST + "Create" button. With it: PUT + "Save" button. Unique-key fields (citizen_id, GID) are `disabled` in edit mode. Auto-generated codes (`farmer_code`, `vendor_code`, factory `code`) are hidden entirely on create and shown as a disabled read-only field on edit. No duplicate CreateXxx/EditXxx pairs.
- **`RowActions` molecule** for table edit/delete buttons — automatically calls `e.stopPropagation()` so row-click handlers (e.g. navigate-to-detail) are not triggered accidentally
- **`ConfirmDialog` atom before destructive actions** — never use `window.confirm()`; always show a `<ConfirmDialog danger>` for delete/reject/revoke. Provides consistent styling and i18n labels
- **Modal popups** for all create/edit forms (not inline). The `Modal` atom accepts a `size` prop (`sm` / `md` / `lg` / `xl`, default `md`) — callers pick the width appropriate for their content: `sm` (~420 px) for confirmations and 1-field forms, `md` (~640 px) for basic forms (event, review), `lg` (~900 px) for forms with the address picker, `xl` (~1200 px) for forms with a map. Every size is naturally responsive: on narrow viewports the modal shrinks inside the overlay's 20-px side padding.
- **`DashboardLayout`** wraps every authenticated page (provides Sidebar + Header)
- **`useI18n()`** — all user-facing text from `t.*` keys (EN + TH). New keys must be added to BOTH `en.ts` and `th.ts` since they are typed `as const`
- **`useAuth()`** — `hasPermission(module, action)` gates sidebar items and UI actions
- **`apiClient`** — auto-refreshes on 401, dispatches `auth:session-expired` on failure
- **`farmStatus.ts`** — replicates backend state machine for UI transition buttons
- **Permission modules** in frontend match backend exactly (`farm_lifecycle`, `traceability`, `settings`)
- **Never silently catch errors** — `.catch(() => {})` is banned. Route errors through `useResource` (which toasts) or catch `ApiClientError` and show a toast
- **Null-safe API arrays** — always `?? []` when the backend might return `null` for empty slices
- **Charts** — Recharts wrapped in `ResponsiveContainer` inside a titled card
- **Maps** — Leaflet `MapContainer` with a fixed pixel height (`height: 400`); import `'leaflet/dist/leaflet.css'` at the top of the file that uses it
- **Derived-from-geometry fields** — values that can be computed from a polygon (centroid `latitude`/`longitude`, geodesic `area_rai`) are emitted by `FarmDrawMap` on every draw/edit and shown as read-only in `FarmForm`. Never let the user type a free-text number that could drift from the drawn shape. Area is computed via the spherical shoelace formula on a WGS-84 sphere (`geodesicAreaM2` in `FarmDrawMap.tsx`) and converted to rai (1 rai = 1,600 m²).

### Naming Conventions

- Components: `PascalCase.tsx`
- Hooks: `useCamelCase.ts`
- Utils/lib: `camelCase.ts`
- Types: `camelCase.types.ts`
- Tests: `camelCase.test.ts` or `PascalCase.test.tsx`
- i18n keys: `camelCase` (e.g., `farmersTitle`, `addFarmer`, `kpiAllFarms`, `chartFarmsByStatus`)

---

## Permission Module Mapping

These module names are consistent between backend RBAC and frontend route guards:

| Module | Backend Routes | Frontend Pages |
|--------|---------------|----------------|
| `users` | /api/users | UsersPage |
| `roles` | /api/roles | RolesPage |
| `farm_lifecycle` | /api/farmers, /api/farms, /api/approvals, /api/farms/:id/events, /snapshots, /status | FarmersPage, FarmsPage, FarmDetailPage, ApprovalQueuePage |
| `traceability` | /api/vendors | VendorsPage |
| `settings` | /api/factories, /api/audit | FactoriesPage |
| `sessions` | /api/sessions | (admin only) |

`GET /api/dashboard/stats` is available to any authenticated user regardless of module permissions.
