package repository

import (
	"context"
	"errors"
	"fmt"

	"gorm.io/gorm"

	"github.com/sta-traceability/backend/internal/domain"
)

type PostgresFarmerRepository struct{ db *gorm.DB }

func NewPostgresFarmerRepository(db *gorm.DB) *PostgresFarmerRepository {
	return &PostgresFarmerRepository{db: db}
}

func (r *PostgresFarmerRepository) FindByID(ctx context.Context, id uint) (*domain.Farmer, error) {
	var f domain.Farmer
	err := r.db.WithContext(ctx).Preload("Subdistrict.District.Province").First(&f, id).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	return &f, err
}

func (r *PostgresFarmerRepository) List(ctx context.Context) ([]domain.Farmer, error) {
	var farmers []domain.Farmer
	err := r.db.WithContext(ctx).Preload("Subdistrict.District.Province").Order("id DESC").Find(&farmers).Error
	return farmers, err
}

func (r *PostgresFarmerRepository) ListPaginated(ctx context.Context, q domain.PageQuery) ([]domain.Farmer, int64, error) {
	var farmers []domain.Farmer
	var total int64
	base := r.db.WithContext(ctx).Model(&domain.Farmer{})
	if err := base.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	err := base.Preload("Subdistrict.District.Province").Order("id DESC").Limit(q.Limit()).Offset(q.Offset()).Find(&farmers).Error
	return farmers, total, err
}

func (r *PostgresFarmerRepository) Create(ctx context.Context, farmer *domain.Farmer) error {
	if err := r.db.WithContext(ctx).Create(farmer).Error; err != nil {
		return fmt.Errorf("creating farmer: %w", err)
	}
	return nil
}

func (r *PostgresFarmerRepository) Update(ctx context.Context, farmer *domain.Farmer) error {
	return r.db.WithContext(ctx).Save(farmer).Error
}

func (r *PostgresFarmerRepository) Delete(ctx context.Context, id uint) error {
	return r.db.WithContext(ctx).Delete(&domain.Farmer{}, id).Error
}

func (r *PostgresFarmerRepository) CountByCodePrefix(ctx context.Context, prefix string) (int64, error) {
	var count int64
	err := r.db.WithContext(ctx).Model(&domain.Farmer{}).Where("farmer_code LIKE ?", prefix+"%").Count(&count).Error
	return count, err
}
