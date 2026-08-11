package repository

import (
	"context"

	"gorm.io/gorm"

	"github.com/sta-traceability/backend/internal/domain"
)

// --- Country ---

type PostgresCountryRepository struct {
	db *gorm.DB
}

func NewPostgresCountryRepository(db *gorm.DB) *PostgresCountryRepository {
	return &PostgresCountryRepository{db: db}
}

func (r *PostgresCountryRepository) List(ctx context.Context) ([]domain.Country, error) {
	var rows []domain.Country
	err := r.db.WithContext(ctx).Order("name_en ASC").Find(&rows).Error
	return rows, err
}

func (r *PostgresCountryRepository) FindByID(ctx context.Context, id uint) (*domain.Country, error) {
	var row domain.Country
	if err := r.db.WithContext(ctx).First(&row, id).Error; err != nil {
		return nil, err
	}
	return &row, nil
}

func (r *PostgresCountryRepository) Count(ctx context.Context) (int64, error) {
	var n int64
	err := r.db.WithContext(ctx).Model(&domain.Country{}).Count(&n).Error
	return n, err
}

func (r *PostgresCountryRepository) CreateBatch(ctx context.Context, rows []domain.Country) error {
	if len(rows) == 0 {
		return nil
	}
	return r.db.WithContext(ctx).CreateInBatches(rows, 200).Error
}

// --- Province ---

type PostgresProvinceRepository struct {
	db *gorm.DB
}

func NewPostgresProvinceRepository(db *gorm.DB) *PostgresProvinceRepository {
	return &PostgresProvinceRepository{db: db}
}

func (r *PostgresProvinceRepository) ListByCountryID(ctx context.Context, countryID uint) ([]domain.Province, error) {
	var rows []domain.Province
	err := r.db.WithContext(ctx).Where("country_id = ?", countryID).Order("name_en ASC").Find(&rows).Error
	return rows, err
}

func (r *PostgresProvinceRepository) FindByID(ctx context.Context, id uint) (*domain.Province, error) {
	var row domain.Province
	if err := r.db.WithContext(ctx).First(&row, id).Error; err != nil {
		return nil, err
	}
	return &row, nil
}

func (r *PostgresProvinceRepository) Count(ctx context.Context) (int64, error) {
	var n int64
	err := r.db.WithContext(ctx).Model(&domain.Province{}).Count(&n).Error
	return n, err
}

func (r *PostgresProvinceRepository) CreateBatch(ctx context.Context, rows []domain.Province) error {
	if len(rows) == 0 {
		return nil
	}
	return r.db.WithContext(ctx).CreateInBatches(rows, 200).Error
}

// --- District ---

type PostgresDistrictRepository struct {
	db *gorm.DB
}

func NewPostgresDistrictRepository(db *gorm.DB) *PostgresDistrictRepository {
	return &PostgresDistrictRepository{db: db}
}

func (r *PostgresDistrictRepository) ListByProvinceID(ctx context.Context, provinceID uint) ([]domain.District, error) {
	var rows []domain.District
	err := r.db.WithContext(ctx).Where("province_id = ?", provinceID).Order("name_en ASC").Find(&rows).Error
	return rows, err
}

func (r *PostgresDistrictRepository) FindByID(ctx context.Context, id uint) (*domain.District, error) {
	var row domain.District
	if err := r.db.WithContext(ctx).First(&row, id).Error; err != nil {
		return nil, err
	}
	return &row, nil
}

func (r *PostgresDistrictRepository) Count(ctx context.Context) (int64, error) {
	var n int64
	err := r.db.WithContext(ctx).Model(&domain.District{}).Count(&n).Error
	return n, err
}

func (r *PostgresDistrictRepository) CreateBatch(ctx context.Context, rows []domain.District) error {
	if len(rows) == 0 {
		return nil
	}
	return r.db.WithContext(ctx).CreateInBatches(rows, 500).Error
}

// --- Subdistrict ---

type PostgresSubdistrictRepository struct {
	db *gorm.DB
}

func NewPostgresSubdistrictRepository(db *gorm.DB) *PostgresSubdistrictRepository {
	return &PostgresSubdistrictRepository{db: db}
}

func (r *PostgresSubdistrictRepository) ListByDistrictID(ctx context.Context, districtID uint) ([]domain.Subdistrict, error) {
	var rows []domain.Subdistrict
	err := r.db.WithContext(ctx).Where("district_id = ?", districtID).Order("name_en ASC").Find(&rows).Error
	return rows, err
}

func (r *PostgresSubdistrictRepository) FindByID(ctx context.Context, id uint) (*domain.Subdistrict, error) {
	var row domain.Subdistrict
	if err := r.db.WithContext(ctx).First(&row, id).Error; err != nil {
		return nil, err
	}
	return &row, nil
}

func (r *PostgresSubdistrictRepository) Count(ctx context.Context) (int64, error) {
	var n int64
	err := r.db.WithContext(ctx).Model(&domain.Subdistrict{}).Count(&n).Error
	return n, err
}

func (r *PostgresSubdistrictRepository) CreateBatch(ctx context.Context, rows []domain.Subdistrict) error {
	if len(rows) == 0 {
		return nil
	}
	return r.db.WithContext(ctx).CreateInBatches(rows, 500).Error
}
