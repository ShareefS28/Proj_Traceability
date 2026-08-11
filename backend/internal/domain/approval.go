package domain

import "time"

// ApprovalRequest is a generic approval workflow record usable by any module.
type ApprovalRequest struct {
	ID            uint       `json:"id" gorm:"column:id;primarykey"`
	EntityType    string     `json:"entity_type" gorm:"column:entity_type;not null;index:idx_approval_requests_entity"`
	EntityID      uint       `json:"entity_id" gorm:"column:entity_id;not null;index:idx_approval_requests_entity"`
	RequestType   string     `json:"request_type" gorm:"column:request_type;not null"`
	OldValue      string     `json:"old_value" gorm:"column:old_value;type:text"`
	NewValue      string     `json:"new_value" gorm:"column:new_value;type:text"`
	Reason        string     `json:"reason" gorm:"column:reason;type:text"`
	Status        string     `json:"status" gorm:"column:status;not null;default:'pending';index:idx_approval_requests_status"`
	RequestedByID uint       `json:"requested_by_id" gorm:"column:requested_by_id;not null"`
	RequestedBy   string     `json:"requested_by" gorm:"column:requested_by;not null"`
	ReviewedByID  *uint      `json:"reviewed_by_id" gorm:"column:reviewed_by_id"`
	ReviewedBy    string     `json:"reviewed_by" gorm:"column:reviewed_by"`
	ReviewNote    string     `json:"review_note" gorm:"column:review_note;type:text"`
	ReviewedAt    *time.Time `json:"reviewed_at" gorm:"column:reviewed_at"`
	CreatedAt     time.Time  `json:"created_at" gorm:"column:created_at;index:idx_approval_requests_created_at"`
	UpdatedAt     time.Time  `json:"updated_at" gorm:"column:updated_at"`
}

func (ApprovalRequest) TableName() string { return "txn_approval_requests" }

// Approval statuses
const (
	ApprovalStatusPending  = "pending"
	ApprovalStatusApproved = "approved"
	ApprovalStatusRejected = "rejected"
	ApprovalStatusReturned = "returned"
)

// Approval entity types
const (
	ApprovalEntityFarm = "farm"
)

// Approval request types
const (
	ApprovalRequestStatusChange = "status_change"
)

// ReviewApprovalRequest is the payload for approving/rejecting/returning.
type ReviewApprovalRequest struct {
	Action string `json:"action" binding:"required"` // approve | reject | return
	Note   string `json:"note"`
}
