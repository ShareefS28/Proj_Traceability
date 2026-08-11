package repository

import (
	"context"
	"fmt"

	"gorm.io/gorm"

	"github.com/sta-traceability/backend/internal/domain"
)

// --- Role Repository ---

type PostgresRoleRepository struct {
	db *gorm.DB
}

func NewPostgresRoleRepository(db *gorm.DB) *PostgresRoleRepository {
	return &PostgresRoleRepository{db: db}
}

func (r *PostgresRoleRepository) FindByID(ctx context.Context, id uint) (*domain.Role, error) {
	var role domain.Role
	err := r.db.WithContext(ctx).Preload("Permissions").First(&role, id).Error
	if err == gorm.ErrRecordNotFound {
		return nil, nil
	}
	return &role, err
}

func (r *PostgresRoleRepository) FindByName(ctx context.Context, name string) (*domain.Role, error) {
	var role domain.Role
	err := r.db.WithContext(ctx).Where("name = ?", name).First(&role).Error
	if err == gorm.ErrRecordNotFound {
		return nil, nil
	}
	return &role, err
}

func (r *PostgresRoleRepository) List(ctx context.Context) ([]domain.Role, error) {
	var roles []domain.Role
	err := r.db.WithContext(ctx).Preload("Permissions").Find(&roles).Error
	return roles, err
}

func (r *PostgresRoleRepository) Create(ctx context.Context, role *domain.Role) error {
	return r.db.WithContext(ctx).Create(role).Error
}

func (r *PostgresRoleRepository) Update(ctx context.Context, role *domain.Role) error {
	return r.db.WithContext(ctx).Save(role).Error
}

func (r *PostgresRoleRepository) Delete(ctx context.Context, id uint) error {
	// Check if any users reference this role
	var count int64
	r.db.WithContext(ctx).Model(&domain.User{}).Where("role_id = ?", id).Count(&count)
	if count > 0 {
		return domain.ErrRoleInUse
	}
	return r.db.WithContext(ctx).Delete(&domain.Role{}, id).Error
}

func (r *PostgresRoleRepository) SetPermissions(ctx context.Context, roleID uint, permissionIDs []uint) error {
	var role domain.Role
	if err := r.db.WithContext(ctx).First(&role, roleID).Error; err != nil {
		return fmt.Errorf("finding role: %w", err)
	}

	var perms []domain.Permission
	if len(permissionIDs) > 0 {
		r.db.WithContext(ctx).Where("id IN ?", permissionIDs).Find(&perms)
	}

	return r.db.WithContext(ctx).Model(&role).Association("Permissions").Replace(perms)
}

func (r *PostgresRoleRepository) GetPermissionKeys(ctx context.Context, roleID uint) ([]string, error) {
	var role domain.Role
	err := r.db.WithContext(ctx).Preload("Permissions").First(&role, roleID).Error
	if err != nil {
		return nil, err
	}
	keys := make([]string, len(role.Permissions))
	for i, p := range role.Permissions {
		keys[i] = p.Key()
	}
	return keys, nil
}

// --- Permission Repository ---

type PostgresPermissionRepository struct {
	db *gorm.DB
}

func NewPostgresPermissionRepository(db *gorm.DB) *PostgresPermissionRepository {
	return &PostgresPermissionRepository{db: db}
}

func (r *PostgresPermissionRepository) List(ctx context.Context) ([]domain.Permission, error) {
	var perms []domain.Permission
	err := r.db.WithContext(ctx).Order("module, action").Find(&perms).Error
	return perms, err
}

func (r *PostgresPermissionRepository) FindByIDs(ctx context.Context, ids []uint) ([]domain.Permission, error) {
	var perms []domain.Permission
	err := r.db.WithContext(ctx).Where("id IN ?", ids).Find(&perms).Error
	return perms, err
}

func (r *PostgresPermissionRepository) CreateBatch(ctx context.Context, permissions []domain.Permission) error {
	// Use ON CONFLICT DO NOTHING to avoid duplicates on re-seed
	return r.db.WithContext(ctx).
		Clauses().
		Create(&permissions).Error
}
