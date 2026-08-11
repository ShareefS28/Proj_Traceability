package repository

import (
	"context"
	"errors"
	"fmt"

	"gorm.io/gorm"

	"github.com/sta-traceability/backend/internal/domain"
)

type PostgresVendorRepository struct{ db *gorm.DB }

func NewPostgresVendorRepository(db *gorm.DB) *PostgresVendorRepository {
	return &PostgresVendorRepository{db: db}
}

func (r *PostgresVendorRepository) FindByID(ctx context.Context, id uint) (*domain.Vendor, error) {
	var v domain.Vendor
	err := r.db.WithContext(ctx).Preload("Factory").Preload("Subdistrict.District.Province").First(&v, id).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	return &v, err
}

func (r *PostgresVendorRepository) List(ctx context.Context) ([]domain.Vendor, error) {
	var vendors []domain.Vendor
	err := r.db.WithContext(ctx).Preload("Factory").Preload("Subdistrict.District.Province").Order("id DESC").Find(&vendors).Error
	return vendors, err
}

func (r *PostgresVendorRepository) ListPaginated(ctx context.Context, q domain.PageQuery) ([]domain.Vendor, int64, error) {
	var vendors []domain.Vendor
	var total int64
	base := r.db.WithContext(ctx).Model(&domain.Vendor{})
	if err := base.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	err := base.Preload("Factory").Preload("Subdistrict.District.Province").Order("id DESC").Limit(q.Limit()).Offset(q.Offset()).Find(&vendors).Error
	return vendors, total, err
}

func (r *PostgresVendorRepository) Create(ctx context.Context, vendor *domain.Vendor) error {
	if err := r.db.WithContext(ctx).Create(vendor).Error; err != nil {
		return fmt.Errorf("creating vendor: %w", err)
	}
	return nil
}

func (r *PostgresVendorRepository) Update(ctx context.Context, vendor *domain.Vendor) error {
	return r.db.WithContext(ctx).Save(vendor).Error
}

func (r *PostgresVendorRepository) Delete(ctx context.Context, id uint) error {
	return r.db.WithContext(ctx).Delete(&domain.Vendor{}, id).Error
}

func (r *PostgresVendorRepository) CountByCodePrefix(ctx context.Context, prefix string) (int64, error) {
	var count int64
	err := r.db.WithContext(ctx).Model(&domain.Vendor{}).Where("vendor_code LIKE ?", prefix+"%").Count(&count).Error
	return count, err
}
