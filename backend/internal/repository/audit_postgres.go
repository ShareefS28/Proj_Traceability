package repository

import (
	"context"

	"gorm.io/gorm"

	"github.com/sta-traceability/backend/internal/domain"
)

type PostgresAuditTrailRepository struct{ db *gorm.DB }

func NewPostgresAuditTrailRepository(db *gorm.DB) *PostgresAuditTrailRepository {
	return &PostgresAuditTrailRepository{db: db}
}

func (r *PostgresAuditTrailRepository) Create(ctx context.Context, entry *domain.AuditTrail) error {
	return r.db.WithContext(ctx).Create(entry).Error
}

func (r *PostgresAuditTrailRepository) ListByTable(ctx context.Context, tableName string, recordID uint) ([]domain.AuditTrail, error) {
	var entries []domain.AuditTrail
	err := r.db.WithContext(ctx).Where("table_name = ? AND record_id = ?", tableName, recordID).Order("created_at DESC").Find(&entries).Error
	return entries, err
}
