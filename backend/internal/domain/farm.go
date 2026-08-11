package domain

import "time"

type Farm struct {
	ID            uint         `json:"id" gorm:"column:id;primarykey"`
	GID           string       `json:"gid" gorm:"column:gid;uniqueIndex:idx_farms_gid;not null"`
	FarmerID      uint         `json:"farmer_id" gorm:"column:farmer_id;not null;index:fk_farms_farmer_id"`
	Farmer        Farmer       `json:"farmer" gorm:"foreignKey:FarmerID"`
	AreaRai       float64      `json:"area_rai" gorm:"column:area_rai"`
	Latitude      *float64     `json:"latitude" gorm:"column:latitude"`
	Longitude     *float64     `json:"longitude" gorm:"column:longitude"`
	Polygon       string       `json:"polygon,omitempty" gorm:"column:polygon;type:text"`
	SubdistrictID *uint        `json:"subdistrict_id" gorm:"column:subdistrict_id;index:fk_farms_subdistrict_id"`
	Subdistrict   *Subdistrict `json:"subdistrict,omitempty" gorm:"foreignKey:SubdistrictID"`
	Status        string       `json:"status" gorm:"column:status;not null;default:'draft';index:idx_farms_status"`
	RiskLevel     string       `json:"risk_level" gorm:"column:risk_level"`
	CreatedAt     time.Time    `json:"created_at" gorm:"column:created_at"`
	UpdatedAt     time.Time    `json:"updated_at" gorm:"column:updated_at"`
}

func (Farm) TableName() string { return "mt_farms" }

// Farm lifecycle statuses
const (
	FarmStatusDraft         = "draft"
	FarmStatusPendingVerify = "pending_verification"
	FarmStatusApproved      = "approved"
	FarmStatusActive        = "active"
	FarmStatusYoungRubber   = "young_rubber"
	FarmStatusMatureRubber  = "mature_rubber"
	FarmStatusNonRubber     = "non_rubber"
	FarmStatusSuspended     = "suspended"
	FarmStatusArchived      = "archived"
)

// farmTransitions defines the allowed status transitions (state machine).
var farmTransitions = map[string][]string{
	FarmStatusDraft:         {FarmStatusPendingVerify},
	FarmStatusPendingVerify: {FarmStatusApproved, FarmStatusDraft},
	FarmStatusApproved:      {FarmStatusActive},
	FarmStatusActive:        {FarmStatusYoungRubber, FarmStatusMatureRubber, FarmStatusNonRubber, FarmStatusSuspended},
	FarmStatusYoungRubber:   {FarmStatusMatureRubber, FarmStatusSuspended},
	FarmStatusMatureRubber:  {FarmStatusActive, FarmStatusSuspended, FarmStatusNonRubber},
	FarmStatusSuspended:     {FarmStatusActive},
	FarmStatusNonRubber:     {FarmStatusArchived},
	FarmStatusArchived:      {},
}

// transitionsNeedingApproval are sensitive transitions that must go through the approval workflow.
var transitionsNeedingApproval = map[string]bool{
	FarmStatusApproved: true, // pending_verification -> approved
	FarmStatusArchived: true, // non_rubber -> archived
}

// CanTransition reports whether a farm may move from one status to another.
func CanTransition(from, to string) bool {
	for _, allowed := range farmTransitions[from] {
		if allowed == to {
			return true
		}
	}
	return false
}

// AllowedTransitions returns the valid next statuses for a given status.
func AllowedTransitions(from string) []string {
	next := farmTransitions[from]
	if next == nil {
		return []string{}
	}
	return next
}

// TransitionNeedsApproval reports whether moving to the target status requires approval.
func TransitionNeedsApproval(to string) bool {
	return transitionsNeedingApproval[to]
}

type CreateFarmRequest struct {
	FarmerID      uint     `json:"farmer_id" binding:"required"`
	AreaRai       float64  `json:"area_rai"`
	Latitude      *float64 `json:"latitude"`
	Longitude     *float64 `json:"longitude"`
	Polygon       string   `json:"polygon"`
	SubdistrictID *uint    `json:"subdistrict_id"`
}

type UpdateFarmRequest struct {
	AreaRai       *float64 `json:"area_rai"`
	Latitude      *float64 `json:"latitude"`
	Longitude     *float64 `json:"longitude"`
	Polygon       *string  `json:"polygon"`
	SubdistrictID *uint    `json:"subdistrict_id"`
	Status        *string  `json:"status"`
	RiskLevel     *string  `json:"risk_level"`
}
