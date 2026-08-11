package domain

import "time"

// FarmSnapshot stores a point-in-time version of a farm's key data.
type FarmSnapshot struct {
	ID          uint      `json:"id" gorm:"column:id;primarykey"`
	FarmID      uint      `json:"farm_id" gorm:"column:farm_id;not null;index:idx_farm_snapshots_farm_id"`
	Version     int       `json:"version" gorm:"column:version;not null"`
	GID         string    `json:"gid" gorm:"column:gid;not null"`
	AreaRai     float64   `json:"area_rai" gorm:"column:area_rai"`
	Status      string    `json:"status" gorm:"column:status;not null"`
	RiskLevel   string    `json:"risk_level" gorm:"column:risk_level"`
	Snapshot    string    `json:"snapshot" gorm:"column:snapshot;type:text"`
	CreatedByID uint      `json:"created_by_id" gorm:"column:created_by_id;not null"`
	CreatedBy   string    `json:"created_by" gorm:"column:created_by;not null"`
	CreatedAt   time.Time `json:"created_at" gorm:"column:created_at;index:idx_farm_snapshots_created_at"`
}

func (FarmSnapshot) TableName() string { return "log_farm_snapshots" }
