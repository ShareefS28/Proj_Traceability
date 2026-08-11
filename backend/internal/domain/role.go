package domain

import "time"

type Role struct {
	ID          uint         `json:"id" gorm:"column:id;primarykey"`
	Name        string       `json:"name" gorm:"column:name;uniqueIndex:idx_roles_name;not null"`
	Description string       `json:"description" gorm:"column:description"`
	Permissions []Permission `json:"permissions" gorm:"many2many:mt_role_permissions;"`
	CreatedAt   time.Time    `json:"created_at" gorm:"column:created_at"`
	UpdatedAt   time.Time    `json:"updated_at" gorm:"column:updated_at"`
}

func (Role) TableName() string { return "mt_roles" }

type Permission struct {
	ID          uint   `json:"id" gorm:"column:id;primarykey"`
	Module      string `json:"module" gorm:"column:module;not null;uniqueIndex:idx_permissions_module_action"`
	Action      string `json:"action" gorm:"column:action;not null;uniqueIndex:idx_permissions_module_action"`
	Description string `json:"description" gorm:"column:description"`
}

func (Permission) TableName() string { return "enum_permissions" }

// Key returns the permission string format "module:action"
func (p Permission) Key() string {
	return p.Module + ":" + p.Action
}

// Modules
const (
	ModuleUsers          = "users"
	ModuleFarmLifecycle  = "farm_lifecycle"
	ModuleRiskAssessment = "risk_assessment"
	ModuleYieldQuota     = "yield_quota"
	ModuleTraceability   = "traceability"
	ModuleDueDiligence   = "due_diligence"
	ModuleSettings       = "settings"
	ModuleSessions       = "sessions"
	ModuleRoles          = "roles"
)

// Actions
const (
	ActionCreate  = "create"
	ActionRead    = "read"
	ActionUpdate  = "update"
	ActionDelete  = "delete"
	ActionApprove = "approve"
	ActionReject  = "reject"
	ActionExport  = "export"
	ActionImport  = "import"
)

// HasPermission checks if a list of permissions contains module:action or wildcard
func HasPermission(permissions []string, module, action string) bool {
	target := module + ":" + action
	for _, p := range permissions {
		if p == "*:*" || p == target || p == module+":*" || p == "*:"+action {
			return true
		}
	}
	return false
}

type CreateRoleRequest struct {
	Name        string `json:"name" binding:"required"`
	Description string `json:"description"`
}

type UpdateRolePermissionsRequest struct {
	PermissionIDs []uint `json:"permission_ids" binding:"required"`
}
