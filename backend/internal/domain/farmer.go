package domain

import "time"

type Farmer struct {
	ID            uint         `json:"id" gorm:"column:id;primarykey"`
	FarmerCode    string       `json:"farmer_code" gorm:"column:farmer_code;uniqueIndex:idx_farmers_farmer_code;not null"`
	CitizenID     string       `json:"citizen_id" gorm:"column:citizen_id;uniqueIndex:idx_farmers_citizen_id;not null"`
	FirstName     string       `json:"first_name" gorm:"column:first_name;not null"`
	LastName      string       `json:"last_name" gorm:"column:last_name;not null"`
	Phone         string       `json:"phone" gorm:"column:phone"`
	SubdistrictID *uint        `json:"subdistrict_id" gorm:"column:subdistrict_id;index:fk_farmers_subdistrict_id"`
	Subdistrict   *Subdistrict `json:"subdistrict,omitempty" gorm:"foreignKey:SubdistrictID"`
	CreatedAt     time.Time    `json:"created_at" gorm:"column:created_at"`
	UpdatedAt     time.Time    `json:"updated_at" gorm:"column:updated_at"`
}

func (Farmer) TableName() string { return "mt_farmers" }

type CreateFarmerRequest struct {
	CitizenID     string `json:"citizen_id" binding:"required"`
	FirstName     string `json:"first_name" binding:"required"`
	LastName      string `json:"last_name" binding:"required"`
	Phone         string `json:"phone"`
	SubdistrictID *uint  `json:"subdistrict_id"`
}

type UpdateFarmerRequest struct {
	FirstName     *string `json:"first_name"`
	LastName      *string `json:"last_name"`
	Phone         *string `json:"phone"`
	SubdistrictID *uint   `json:"subdistrict_id"`
}
