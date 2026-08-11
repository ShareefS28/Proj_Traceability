package repository

import (
	"context"
	"fmt"
	"time"

	"gorm.io/gorm"

	"github.com/sta-traceability/backend/internal/domain"
)

type PostgresSessionRepository struct {
	db *gorm.DB
}

func NewPostgresSessionRepository(db *gorm.DB) *PostgresSessionRepository {
	return &PostgresSessionRepository{db: db}
}

func (r *PostgresSessionRepository) Create(ctx context.Context, session *domain.Session) error {
	if err := r.db.WithContext(ctx).Create(session).Error; err != nil {
		return fmt.Errorf("creating session: %w", err)
	}
	return nil
}

func (r *PostgresSessionRepository) FindByTokenID(ctx context.Context, tokenID string) (*domain.Session, error) {
	var session domain.Session
	err := r.db.WithContext(ctx).Where("token_id = ?", tokenID).First(&session).Error
	if err == gorm.ErrRecordNotFound {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("finding session: %w", err)
	}
	return &session, nil
}

func (r *PostgresSessionRepository) FindByRefreshToken(ctx context.Context, refreshToken string) (*domain.Session, error) {
	var session domain.Session
	err := r.db.WithContext(ctx).Where("refresh_token = ?", refreshToken).First(&session).Error
	if err == gorm.ErrRecordNotFound {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("finding session by refresh token: %w", err)
	}
	return &session, nil
}

func (r *PostgresSessionRepository) CountByUserID(ctx context.Context, userID uint) (int64, error) {
	var count int64
	err := r.db.WithContext(ctx).Model(&domain.Session{}).Where("user_id = ?", userID).Count(&count).Error
	return count, err
}

func (r *PostgresSessionRepository) ListByUserID(ctx context.Context, userID uint) ([]domain.Session, error) {
	var sessions []domain.Session
	err := r.db.WithContext(ctx).Where("user_id = ?", userID).Order("last_activity_at DESC").Find(&sessions).Error
	return sessions, err
}

func (r *PostgresSessionRepository) UpdateLastActivity(ctx context.Context, tokenID string) error {
	return r.db.WithContext(ctx).Model(&domain.Session{}).
		Where("token_id = ?", tokenID).
		Update("last_activity_at", time.Now()).Error
}

func (r *PostgresSessionRepository) Delete(ctx context.Context, tokenID string) error {
	return r.db.WithContext(ctx).Where("token_id = ?", tokenID).Delete(&domain.Session{}).Error
}

func (r *PostgresSessionRepository) DeleteAllByUserID(ctx context.Context, userID uint) error {
	return r.db.WithContext(ctx).Where("user_id = ?", userID).Delete(&domain.Session{}).Error
}

func (r *PostgresSessionRepository) DeleteOldestByUserID(ctx context.Context, userID uint) error {
	var oldest domain.Session
	err := r.db.WithContext(ctx).Where("user_id = ?", userID).Order("last_activity_at ASC").First(&oldest).Error
	if err != nil {
		return err
	}
	return r.db.WithContext(ctx).Delete(&oldest).Error
}

func (r *PostgresSessionRepository) DeleteExpired(ctx context.Context) error {
	return r.db.WithContext(ctx).Where("expires_at < ?", time.Now()).Delete(&domain.Session{}).Error
}

// --- Login History ---

type PostgresLoginHistoryRepository struct {
	db *gorm.DB
}

func NewPostgresLoginHistoryRepository(db *gorm.DB) *PostgresLoginHistoryRepository {
	return &PostgresLoginHistoryRepository{db: db}
}

func (r *PostgresLoginHistoryRepository) Create(ctx context.Context, entry *domain.LoginHistory) error {
	return r.db.WithContext(ctx).Create(entry).Error
}

func (r *PostgresLoginHistoryRepository) ListByUserID(ctx context.Context, userID uint, limit int) ([]domain.LoginHistory, error) {
	var entries []domain.LoginHistory
	err := r.db.WithContext(ctx).Where("user_id = ?", userID).Order("created_at DESC").Limit(limit).Find(&entries).Error
	return entries, err
}
