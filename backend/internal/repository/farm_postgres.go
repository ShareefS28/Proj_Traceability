package repository

import (
	"context"
	"errors"
	"fmt"

	"gorm.io/gorm"

	"github.com/sta-traceability/backend/internal/domain"
)

type PostgresFarmRepository struct{ db *gorm.DB }

func NewPostgresFarmRepository(db *gorm.DB) *PostgresFarmRepository {
	return &PostgresFarmRepository{db: db}
}

func (r *PostgresFarmRepository) FindByID(ctx context.Context, id uint) (*domain.Farm, error) {
	var f domain.Farm
	err := r.db.WithContext(ctx).Preload("Farmer").Preload("Subdistrict.District.Province").First(&f, id).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	return &f, err
}

func (r *PostgresFarmRepository) FindByGID(ctx context.Context, gid string) (*domain.Farm, error) {
	var f domain.Farm
	err := r.db.WithContext(ctx).Where("gid = ?", gid).First(&f).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	return &f, err
}

func (r *PostgresFarmRepository) List(ctx context.Context) ([]domain.Farm, error) {
	var farms []domain.Farm
	err := r.db.WithContext(ctx).Preload("Farmer").Preload("Subdistrict.District.Province").Order("id DESC").Find(&farms).Error
	return farms, err
}

func (r *PostgresFarmRepository) ListPaginated(ctx context.Context, q domain.PageQuery) ([]domain.Farm, int64, error) {
	var farms []domain.Farm
	var total int64
	base := r.db.WithContext(ctx).Model(&domain.Farm{})
	if err := base.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	err := base.Preload("Farmer").Preload("Subdistrict.District.Province").Order("id DESC").Limit(q.Limit()).Offset(q.Offset()).Find(&farms).Error
	return farms, total, err
}

func (r *PostgresFarmRepository) Create(ctx context.Context, farm *domain.Farm) error {
	if err := r.db.WithContext(ctx).Create(farm).Error; err != nil {
		return fmt.Errorf("creating farm: %w", err)
	}
	return nil
}

func (r *PostgresFarmRepository) Update(ctx context.Context, farm *domain.Farm) error {
	return r.db.WithContext(ctx).Save(farm).Error
}

func (r *PostgresFarmRepository) Delete(ctx context.Context, id uint) error {
	return r.db.WithContext(ctx).Delete(&domain.Farm{}, id).Error
}

func (r *PostgresFarmRepository) CountByGIDPrefix(ctx context.Context, prefix string) (int64, error) {
	var count int64
	err := r.db.WithContext(ctx).Model(&domain.Farm{}).Where("gid LIKE ?", prefix+"%").Count(&count).Error
	return count, err
}
