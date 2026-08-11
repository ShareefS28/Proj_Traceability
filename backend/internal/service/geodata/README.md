# Geography Seed Data

Reference data for the cascading address picker (Country → Province → District → Subdistrict).
Loaded once at startup by `GeographySeeder` (see `../geography_seeder.go`); the seeder is a
no-op if the corresponding table already has rows.

## Files

| File | Rows | Notes |
|------|------|-------|
| `countries.json` | 1 | Thailand only. Add rows here to support additional countries (each with ISO 3166-1 codes). |
| `provinces.json` | 77 | **All 77 Thai provinces** with ISO 3166-2 codes. |
| `districts.json` | 930 | **All Thai districts** (amphoe). Generated from kongvut v2 API. |
| `subdistricts.json` | 7,452 | **All Thai subdistricts** (tambon) with postal codes. Generated from kongvut v2 API. |

## IDs

- `countries.id` — internal numeric (auto-assigned in seed file)
- `provinces.id` — **Thai Ministry of Interior 2-digit province code** (e.g. 10 = Bangkok)
- `districts.id` — **Thai MOI 4-digit district (amphoe) code** (e.g. 1004 = Bang Rak)
- `subdistricts.id` — **Thai MOI 6-digit subdistrict (tambon) code** (e.g. 100404 = Si Lom)

These are the same codes used by all Thai government registries (Land Department,
Rubber Authority of Thailand, MOAC, etc.) so records here can cross-reference official
data sources.

## Data source and regeneration

Districts and subdistricts are derived from
**[`kongvut/thai-province-data`](https://github.com/kongvut/thai-province-data)** (MIT license) —
the standard community dataset used by nearly every Thai project. Refreshed December 2025.

To regenerate against a newer kongvut release, run the one-shot transform script:

```bash
# 1. Download the latest kongvut API files
$TEMP = $env:TEMP
Invoke-WebRequest 'https://raw.githubusercontent.com/kongvut/thai-province-data/refs/heads/master/api/latest/district.json' -OutFile $TEMP/kong_districts.json
Invoke-WebRequest 'https://raw.githubusercontent.com/kongvut/thai-province-data/refs/heads/master/api/latest/sub_district.json' -OutFile $TEMP/kong_subdistricts.json

# 2. Run the transform (writes districts.json and subdistricts.json in this directory)
node backend/internal/service/geodata/transform_kongvut.js
```

The transform derives each district's `province_id` from `Math.floor(districtID / 100)`
because kongvut's own `province_id` is a sequential surrogate that does not match Thai MOI
codes. This works because Thai MOI district codes embed the 2-digit province code as their
first two digits.

Province ISO 3166-2 codes are NOT in kongvut — they live in `provinces.json` and are
maintained manually. If new provinces are ever created (last change was Bueng Kan in 2011),
add the row with its `iso_code`.

## Schema

Each JSON file is an array of objects matching the GORM model in
`backend/internal/domain/geography.go`. The seeder deserializes with the standard
`json` tags on the domain models — do not rename fields without also updating those
models.
