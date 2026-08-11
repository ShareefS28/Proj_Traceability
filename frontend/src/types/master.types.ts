export interface PageMeta {
  total: number
  page: number
  per_page: number
  total_pages: number
}

// Geography (Thailand address hierarchy) --------------------------------------

export interface Country {
  id: number
  iso_alpha2: string
  iso_alpha3: string
  iso_numeric: string
  name_en: string
  name_th: string
}

export interface Province {
  id: number
  country_id: number
  iso_code: string
  name_en: string
  name_th: string
  country?: Country
}

export interface District {
  id: number
  province_id: number
  name_en: string
  name_th: string
  province?: Province
}

export interface Subdistrict {
  id: number
  district_id: number
  name_en: string
  name_th: string
  postal_code: string
  district?: District
}

// Master data ----------------------------------------------------------------

export interface Farmer {
  id: number
  farmer_code: string
  citizen_id: string
  first_name: string
  last_name: string
  phone: string
  subdistrict_id?: number | null
  subdistrict?: Subdistrict
  created_at: string
  updated_at: string
}

export interface Farm {
  id: number
  gid: string
  farmer_id: number
  farmer?: Farmer
  area_rai: number
  latitude: number | null
  longitude: number | null
  polygon: string
  subdistrict_id?: number | null
  subdistrict?: Subdistrict
  status: string
  risk_level: string
  created_at: string
  updated_at: string
}

export interface Vendor {
  id: number
  vendor_code: string
  name: string
  type: string
  subdistrict_id?: number | null
  subdistrict?: Subdistrict
  factory_id?: number
  factory?: Factory
  created_at: string
  updated_at: string
}

export interface Factory {
  id: number
  code: string
  name: string
  subdistrict_id?: number | null
  subdistrict?: Subdistrict
  created_at: string
  updated_at: string
}

export interface AuditTrail {
  id: number
  table_name: string
  record_id: number
  action: string
  old_value: string
  new_value: string
  user_id: number
  user_email: string
  created_at: string
}


export interface FarmEvent {
  id: number
  farm_id: number
  event_type: string
  description: string
  from_status: string
  to_status: string
  actor_id: number
  actor_email: string
  created_at: string
}

export interface ApprovalRequest {
  id: number
  entity_type: string
  entity_id: number
  request_type: string
  old_value: string
  new_value: string
  reason: string
  status: string
  requested_by_id: number
  requested_by: string
  reviewed_by_id?: number
  reviewed_by: string
  review_note: string
  reviewed_at?: string
  created_at: string
  updated_at: string
}

export interface FarmSnapshot {
  id: number
  farm_id: number
  version: number
  gid: string
  area_rai: number
  status: string
  risk_level: string
  snapshot: string
  created_by_id: number
  created_by: string
  created_at: string
}
