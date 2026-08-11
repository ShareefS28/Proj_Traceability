package domain

import "time"

const MaxSessionsPerUser = 5
const SessionIdleTimeout = 30 * time.Minute
const SessionMaxLifetime = 24 * time.Hour
const AccessTokenExpiry = 30 * time.Minute
const RefreshTokenExpiry = 7 * 24 * time.Hour

type Session struct {
	ID             uint      `json:"id" gorm:"column:id;primarykey"`
	UserID         uint      `json:"user_id" gorm:"column:user_id;not null;index:idx_sessions_user_id"`
	TokenID        string    `json:"-" gorm:"column:token_id;uniqueIndex:idx_sessions_token_id;not null"`
	RefreshToken   string    `json:"-" gorm:"column:refresh_token;uniqueIndex:idx_sessions_refresh_token;not null"`
	IPAddress      string    `json:"ip_address" gorm:"column:ip_address;not null"`
	UserAgent      string    `json:"user_agent" gorm:"column:user_agent"`
	CreatedAt      time.Time `json:"created_at" gorm:"column:created_at"`
	LastActivityAt time.Time `json:"last_activity_at" gorm:"column:last_activity_at"`
	ExpiresAt      time.Time `json:"expires_at" gorm:"column:expires_at"`
}

func (Session) TableName() string { return "txn_sessions" }

type LoginHistory struct {
	ID        uint      `json:"id" gorm:"column:id;primarykey"`
	UserID    uint      `json:"user_id" gorm:"column:user_id;not null;index:idx_login_histories_user_id"`
	Email     string    `json:"email" gorm:"column:email;not null"`
	IPAddress string    `json:"ip_address" gorm:"column:ip_address;not null"`
	UserAgent string    `json:"user_agent" gorm:"column:user_agent"`
	Success   bool      `json:"success" gorm:"column:success;not null"`
	Reason    string    `json:"reason,omitempty" gorm:"column:reason"`
	CreatedAt time.Time `json:"created_at" gorm:"column:created_at"`
}

func (LoginHistory) TableName() string { return "log_login_histories" }
