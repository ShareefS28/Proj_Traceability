// Transform kongvut/thai-province-data v2 API JSON into the STA Traceability
// geography seed format. One-shot dev tool — not part of the runtime.
//
// Usage (from repo root, with kong_*.json in %TEMP%):
//   node backend/internal/service/geodata/transform_kongvut.js
//
// Kongvut fields we keep:
//   district:    id (Thai MOI 4-digit), name_th, name_en
//   subdistrict: id (Thai MOI 6-digit), name_th, name_en, zip_code, district_id
//
// Derivations we make:
//   district.province_id = Math.floor(id / 100)   e.g. 1001 -> 10 (Bangkok MOI code)
//     Kongvut's own province_id is a sequential surrogate, not the MOI code, so we
//     ignore it and use the id embedding instead — matches provinces.json PK scheme.

const fs = require('fs')
const path = require('path')

const TEMP = process.env.TEMP || '/tmp'
const OUT_DIR = __dirname

const districtsIn = JSON.parse(fs.readFileSync(path.join(TEMP, 'kong_districts.json'), 'utf8'))
const subdistrictsIn = JSON.parse(fs.readFileSync(path.join(TEMP, 'kong_subdistricts.json'), 'utf8'))

const districtsOut = districtsIn.map((d) => ({
  id: d.id,
  province_id: Math.floor(d.id / 100),
  name_en: d.name_en,
  name_th: d.name_th,
}))

const subdistrictsOut = subdistrictsIn.map((s) => ({
  id: s.id,
  district_id: s.district_id,
  name_en: s.name_en,
  name_th: s.name_th,
  postal_code: String(s.zip_code ?? '').padStart(5, '0'),
}))

fs.writeFileSync(path.join(OUT_DIR, 'districts.json'), JSON.stringify(districtsOut, null, 2))
fs.writeFileSync(path.join(OUT_DIR, 'subdistricts.json'), JSON.stringify(subdistrictsOut, null, 2))

console.log(`Wrote ${districtsOut.length} districts, ${subdistrictsOut.length} subdistricts`)
