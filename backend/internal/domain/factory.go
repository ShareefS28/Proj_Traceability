package domain

import "time"

type Factory struct {
	ID            uint         `json:"id" gorm:"column:id;primarykey"`
	Code          string       `json:"code" gorm:"column:code;uniqueIndex:idx_factories_code;not null"`
	Name          string       `json:"name" gorm:"column:name;not null"`
	SubdistrictID *uint        `json:"subdistrict_id" gorm:"column:subdistrict_id;index:fk_factories_subdistrict_id"`
	Subdistrict   *Subdistrict `json:"subdistrict,omitempty" gorm:"foreignKey:SubdistrictID"`
	CreatedAt     time.Time    `json:"created_at" gorm:"column:created_at"`
	UpdatedAt     time.Time    `json:"updated_at" gorm:"column:updated_at"`
}

func (Factory) TableName() string { return "mt_factories" }

type CreateFactoryRequest struct {
	Name          string `json:"name" binding:"required"`
	SubdistrictID *uint  `json:"subdistrict_id"`
}

type UpdateFactoryRequest struct {
	Name          *string `json:"name"`
	SubdistrictID *uint   `json:"subdistrict_id"`
}
