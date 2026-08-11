package domain

import "time"

type User struct {
	ID        uint      `json:"id" gorm:"column:id;primarykey"`
	Email     string    `json:"email" gorm:"column:email;uniqueIndex:idx_users_email;not null"`
	Name      string    `json:"name" gorm:"column:name;not null"`
	RoleID    uint      `json:"role_id" gorm:"column:role_id;not null;index:fk_users_role_id"`
	Role      Role      `json:"role" gorm:"foreignKey:RoleID"`
	Password  string    `json:"-" gorm:"column:password;not null"`
	CreatedAt time.Time `json:"created_at" gorm:"column:created_at"`
	UpdatedAt time.Time `json:"updated_at" gorm:"column:updated_at"`
}

func (User) TableName() string { return "mt_users" }

type LoginRequest struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required"`
}

type CreateUserRequest struct {
	Email    string `json:"email" binding:"required,email"`
	Name     string `json:"name" binding:"required"`
	Password string `json:"password" binding:"required,min=6"`
	RoleID   uint   `json:"role_id" binding:"required"`
}
