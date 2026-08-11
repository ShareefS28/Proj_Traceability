package domain

import "time"

// FarmEvent records a lifecycle event that occurred on a farm.
type FarmEvent struct {
	ID          uint      `json:"id" gorm:"column:id;primarykey"`
	FarmID      uint      `json:"farm_id" gorm:"column:farm_id;not null;index:idx_farm_events_farm_id"`
	EventType   string    `json:"event_type" gorm:"column:event_type;not null"`
	Description string    `json:"description" gorm:"column:description;type:text"`
	FromStatus  string    `json:"from_status" gorm:"column:from_status"`
	ToStatus    string    `json:"to_status" gorm:"column:to_status"`
	ActorID     uint      `json:"actor_id" gorm:"column:actor_id;not null"`
	ActorEmail  string    `json:"actor_email" gorm:"column:actor_email;not null"`
	CreatedAt   time.Time `json:"created_at" gorm:"column:created_at;index:idx_farm_events_created_at"`
}

func (FarmEvent) TableName() string { return "txn_farm_events" }

// Farm event types
const (
	EventFarmRegistered   = "farm_registered"
	EventStatusChanged    = "status_changed"
	EventPolygonUpdated   = "polygon_updated"
	EventOwnerChanged     = "owner_changed"
	EventLandUseChanged   = "land_use_changed"
	EventReplanting       = "replanting"
	EventNewPlanting      = "new_planting"
	EventTitleDeedUpdated = "title_deed_updated"
	EventRiskReassessed   = "risk_reassessed"
	EventQuotaChanged     = "quota_changed"
	EventOther            = "other"
)

// CreateFarmEventRequest is the payload to log a manual/additional event.
type CreateFarmEventRequest struct {
	EventType   string `json:"event_type" binding:"required"`
	Description string `json:"description" binding:"required"`
}
