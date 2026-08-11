package domain

// Country represents a sovereign country. Seeded from ISO 3166-1 data.
//
// Table: mt_countries (master data)
//
//	id          — internal numeric PK (auto-increment)
//	iso_alpha2  — ISO 3166-1 alpha-2 code (e.g. "TH"). Unique.
//	iso_alpha3  — ISO 3166-1 alpha-3 code (e.g. "THA"). Unique.
//	iso_numeric — ISO 3166-1 numeric code (e.g. "764"). Unique.
//	name_en     — Official English name (e.g. "Thailand")
//	name_th     — Thai name (e.g. "ไทย")
type Country struct {
	ID         uint   `json:"id" gorm:"column:id;primarykey"`
	IsoAlpha2  string `json:"iso_alpha2" gorm:"column:iso_alpha2;uniqueIndex:idx_countries_alpha2;size:2;not null"`
	IsoAlpha3  string `json:"iso_alpha3" gorm:"column:iso_alpha3;uniqueIndex:idx_countries_alpha3;size:3;not null"`
	IsoNumeric string `json:"iso_numeric" gorm:"column:iso_numeric;uniqueIndex:idx_countries_numeric;size:3;not null"`
	NameEn     string `json:"name_en" gorm:"column:name_en;not null"`
	NameTh     string `json:"name_th" gorm:"column:name_th;not null"`
}

func (Country) TableName() string { return "mt_countries" }

// Province is a first-level administrative subdivision.
//
// Table: mt_provinces
//
//	id         — Thai Ministry of Interior 2-digit province code (e.g. 10 = Bangkok)
//	            For non-Thai countries, use a stable numeric code from that country's registry.
//	country_id — FK to mt_countries
//	iso_code   — ISO 3166-2 code (e.g. "TH-10"). Unique globally.
//	name_en    — English name (e.g. "Bangkok")
//	name_th    — Native name (e.g. "กรุงเทพมหานคร")
type Province struct {
	ID        uint     `json:"id" gorm:"column:id;primarykey;autoIncrement:false"`
	CountryID uint     `json:"country_id" gorm:"column:country_id;index:fk_provinces_country_id;not null"`
	Country   *Country `json:"country,omitempty" gorm:"foreignKey:CountryID"`
	IsoCode   string   `json:"iso_code" gorm:"column:iso_code;uniqueIndex:idx_provinces_iso;size:6;not null"`
	NameEn    string   `json:"name_en" gorm:"column:name_en;not null"`
	NameTh    string   `json:"name_th" gorm:"column:name_th;not null"`
}

func (Province) TableName() string { return "mt_provinces" }

// District is a second-level administrative subdivision (Thai "amphoe").
//
// Table: mt_districts
//
//	id          — Thai MOI 4-digit district code
//	province_id — FK to mt_provinces
type District struct {
	ID         uint      `json:"id" gorm:"column:id;primarykey;autoIncrement:false"`
	ProvinceID uint      `json:"province_id" gorm:"column:province_id;index:fk_districts_province_id;not null"`
	Province   *Province `json:"province,omitempty" gorm:"foreignKey:ProvinceID"`
	NameEn     string    `json:"name_en" gorm:"column:name_en;not null"`
	NameTh     string    `json:"name_th" gorm:"column:name_th;not null"`
}

func (District) TableName() string { return "mt_districts" }

// Subdistrict is a third-level administrative subdivision (Thai "tambon").
// Postal code lives at this granularity.
//
// Table: mt_subdistricts
//
//	id          — Thai MOI 6-digit subdistrict code
//	district_id — FK to mt_districts
//	postal_code — Thai postal code (5 digits). One value per subdistrict.
type Subdistrict struct {
	ID         uint      `json:"id" gorm:"column:id;primarykey;autoIncrement:false"`
	DistrictID uint      `json:"district_id" gorm:"column:district_id;index:fk_subdistricts_district_id;not null"`
	District   *District `json:"district,omitempty" gorm:"foreignKey:DistrictID"`
	NameEn     string    `json:"name_en" gorm:"column:name_en;not null"`
	NameTh     string    `json:"name_th" gorm:"column:name_th;not null"`
	PostalCode string    `json:"postal_code" gorm:"column:postal_code;size:10;index:idx_subdistricts_postal_code"`
}

func (Subdistrict) TableName() string { return "mt_subdistricts" }
