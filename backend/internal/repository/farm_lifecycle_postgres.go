package repository

import (
	"context"
	"errors"

	"gorm.io/gorm"

	"github.com/sta-traceability/backend/internal/domain"
)

// --- Farm Event Repository ---

type PostgresFarmEventRepository struct{ db *gorm.DB }

func NewPostgresFarmEventRepository(db *gorm.DB) *PostgresFarmEventRepository {
	return &PostgresFarmEventRepository{db: db}
}

func (r *PostgresFarmEventRepository) Create(ctx context.Context, event *domain.FarmEvent) error {
	return r.db.WithContext(ctx).Create(event).Error
}

func (r *PostgresFarmEventRepository) ListByFarmID(ctx context.Context, farmID uint) ([]domain.FarmEvent, error) {
	var events []domain.FarmEvent
	err := r.db.WithContext(ctx).Where("farm_id = ?", farmID).Order("created_at DESC").Find(&events).Error
	return events, err
}

func (r *PostgresFarmEventRepository) ListRecent(ctx context.Context, limit int) ([]domain.FarmEvent, error) {
	var events []domain.FarmEvent
	err := r.db.WithContext(ctx).Order("created_at DESC").Limit(limit).Find(&events).Error
	return events, err
}

// --- Approval Request Repository ---

type PostgresApprovalRequestRepository struct{ db *gorm.DB }

func NewPostgresApprovalRequestRepository(db *gorm.DB) *PostgresApprovalRequestRepository {
	return &PostgresApprovalRequestRepository{db: db}
}

func (r *PostgresApprovalRequestRepository) Create(ctx context.Context, req *domain.ApprovalRequest) error {
	return r.db.WithContext(ctx).Create(req).Error
}

func (r *PostgresApprovalRequestRepository) FindByID(ctx context.Context, id uint) (*domain.ApprovalRequest, error) {
	var req domain.ApprovalRequest
	err := r.db.WithContext(ctx).First(&req, id).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	return &req, err
}

func (r *PostgresApprovalRequestRepository) ListByStatus(ctx context.Context, status string) ([]domain.ApprovalRequest, error) {
	var reqs []domain.ApprovalRequest
	q := r.db.WithContext(ctx).Order("created_at DESC")
	if status != "" {
		q = q.Where("status = ?", status)
	}
	err := q.Find(&reqs).Error
	return reqs, err
}

func (r *PostgresApprovalRequestRepository) ListByStatusPaginated(ctx context.Context, status string, page domain.PageQuery) ([]domain.ApprovalRequest, int64, error) {
	var reqs []domain.ApprovalRequest
	var total int64
	base := r.db.WithContext(ctx).Model(&domain.ApprovalRequest{})
	if status != "" {
		base = base.Where("status = ?", status)
	}
	if err := base.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	err := base.Order("created_at DESC").Limit(page.Limit()).Offset(page.Offset()).Find(&reqs).Error
	return reqs, total, err
}

func (r *PostgresApprovalRequestRepository) ListByEntity(ctx context.Context, entityType string, entityID uint) ([]domain.ApprovalRequest, error) {
	var reqs []domain.ApprovalRequest
	err := r.db.WithContext(ctx).Where("entity_type = ? AND entity_id = ?", entityType, entityID).Order("created_at DESC").Find(&reqs).Error
	return reqs, err
}

func (r *PostgresApprovalRequestRepository) Update(ctx context.Context, req *domain.ApprovalRequest) error {
	return r.db.WithContext(ctx).Save(req).Error
}

// --- Farm Snapshot Repository ---

type PostgresFarmSnapshotRepository struct{ db *gorm.DB }

func NewPostgresFarmSnapshotRepository(db *gorm.DB) *PostgresFarmSnapshotRepository {
	return &PostgresFarmSnapshotRepository{db: db}
}

func (r *PostgresFarmSnapshotRepository) Create(ctx context.Context, snap *domain.FarmSnapshot) error {
	return r.db.WithContext(ctx).Create(snap).Error
}

func (r *PostgresFarmSnapshotRepository) ListByFarmID(ctx context.Context, farmID uint) ([]domain.FarmSnapshot, error) {
	var snaps []domain.FarmSnapshot
	err := r.db.WithContext(ctx).Where("farm_id = ?", farmID).Order("version DESC").Find(&snaps).Error
	return snaps, err
}

func (r *PostgresFarmSnapshotRepository) LatestVersion(ctx context.Context, farmID uint) (int, error) {
	var snap domain.FarmSnapshot
	err := r.db.WithContext(ctx).Where("farm_id = ?", farmID).Order("version DESC").First(&snap).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return 0, nil
	}
	if err != nil {
		return 0, err
	}
	return snap.Version, nil
}
