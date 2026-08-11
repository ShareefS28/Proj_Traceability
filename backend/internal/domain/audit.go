package domain

import "time"

type AuditTrail struct {
	ID         uint      `json:"id" gorm:"column:id;primarykey"`
	EntityName string    `json:"table_name" gorm:"column:table_name;not null;index:idx_audit_trails_table_record"`
	RecordID   uint      `json:"record_id" gorm:"column:record_id;not null;index:idx_audit_trails_table_record"`
	Action     string    `json:"action" gorm:"column:action;not null"`
	OldValue   string    `json:"old_value" gorm:"column:old_value;type:text"`
	NewValue   string    `json:"new_value" gorm:"column:new_value;type:text"`
	UserID     uint      `json:"user_id" gorm:"column:user_id;not null;index:idx_audit_trails_user_id"`
	UserEmail  string    `json:"user_email" gorm:"column:user_email;not null"`
	CreatedAt  time.Time `json:"created_at" gorm:"column:created_at;index:idx_audit_trails_created_at"`
}

func (AuditTrail) TableName() string { return "log_audit_trails" }
