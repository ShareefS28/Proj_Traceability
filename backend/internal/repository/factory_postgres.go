package repository

import (
	"context"
	"errors"
	"fmt"

	"gorm.io/gorm"

	"github.com/sta-traceability/backend/internal/domain"
)

type PostgresFactoryRepository struct{ db *gorm.DB }

func NewPostgresFactoryRepository(db *gorm.DB) *PostgresFactoryRepository {
	return &PostgresFactoryRepository{db: db}
}

func (r *PostgresFactoryRepository) FindByID(ctx context.Context, id uint) (*domain.Factory, error) {
	var f domain.Factory
	err := r.db.WithContext(ctx).Preload("Subdistrict.District.Province").First(&f, id).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	return &f, err
}

func (r *PostgresFactoryRepository) List(ctx context.Context) ([]domain.Factory, error) {
	var factories []domain.Factory
	err := r.db.WithContext(ctx).Preload("Subdistrict.District.Province").Order("id DESC").Find(&factories).Error
	return factories, err
}

func (r *PostgresFactoryRepository) ListPaginated(ctx context.Context, q domain.PageQuery) ([]domain.Factory, int64, error) {
	var factories []domain.Factory
	var total int64
	base := r.db.WithContext(ctx).Model(&domain.Factory{})
	if err := base.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	err := base.Preload("Subdistrict.District.Province").Order("id DESC").Limit(q.Limit()).Offset(q.Offset()).Find(&factories).Error
	return factories, total, err
}

func (r *PostgresFactoryRepository) Create(ctx context.Context, factory *domain.Factory) error {
	if err := r.db.WithContext(ctx).Create(factory).Error; err != nil {
		return fmt.Errorf("creating factory: %w", err)
	}
	return nil
}

func (r *PostgresFactoryRepository) Update(ctx context.Context, factory *domain.Factory) error {
	return r.db.WithContext(ctx).Save(factory).Error
}

func (r *PostgresFactoryRepository) Delete(ctx context.Context, id uint) error {
	return r.db.WithContext(ctx).Delete(&domain.Factory{}, id).Error
}

func (r *PostgresFactoryRepository) CountByCodePrefix(ctx context.Context, prefix string) (int64, error) {
	var count int64
	err := r.db.WithContext(ctx).Model(&domain.Factory{}).Where("code LIKE ?", prefix+"%").Count(&count).Error
	return count, err
}
