package domain

import "time"

type Vendor struct {
	ID            uint         `json:"id" gorm:"column:id;primarykey"`
	VendorCode    string       `json:"vendor_code" gorm:"column:vendor_code;uniqueIndex:idx_vendors_vendor_code;not null"`
	Name          string       `json:"name" gorm:"column:name;not null"`
	Type          string       `json:"type" gorm:"column:type"`
	SubdistrictID *uint        `json:"subdistrict_id" gorm:"column:subdistrict_id;index:fk_vendors_subdistrict_id"`
	Subdistrict   *Subdistrict `json:"subdistrict,omitempty" gorm:"foreignKey:SubdistrictID"`
	FactoryID     *uint        `json:"factory_id" gorm:"column:factory_id;index:fk_vendors_factory_id"`
	Factory       *Factory     `json:"factory,omitempty" gorm:"foreignKey:FactoryID"`
	CreatedAt     time.Time    `json:"created_at" gorm:"column:created_at"`
	UpdatedAt     time.Time    `json:"updated_at" gorm:"column:updated_at"`
}

func (Vendor) TableName() string { return "mt_vendors" }

type CreateVendorRequest struct {
	Name          string `json:"name" binding:"required"`
	Type          string `json:"type"`
	SubdistrictID *uint  `json:"subdistrict_id"`
	FactoryID     *uint  `json:"factory_id"`
}

type UpdateVendorRequest struct {
	Name          *string `json:"name"`
	Type          *string `json:"type"`
	SubdistrictID *uint   `json:"subdistrict_id"`
	FactoryID     *uint   `json:"factory_id"`
}
