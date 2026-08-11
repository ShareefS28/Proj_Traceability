package service

import (
	"context"

	"github.com/sta-traceability/backend/internal/domain"
)

// GeographyService serves reference lookups for the cascading address picker:
// Country → Province → District → Subdistrict.
//
// All list methods are read-only. Seed data is loaded once at startup by
// GeographySeeder — see geography_seeder.go.
type GeographyService struct {
	countryRepo     domain.CountryRepository
	provinceRepo    domain.ProvinceRepository
	districtRepo    domain.DistrictRepository
	subdistrictRepo domain.SubdistrictRepository
}

func NewGeographyService(
	countryRepo domain.CountryRepository,
	provinceRepo domain.ProvinceRepository,
	districtRepo domain.DistrictRepository,
	subdistrictRepo domain.SubdistrictRepository,
) *GeographyService {
	return &GeographyService{
		countryRepo:     countryRepo,
		provinceRepo:    provinceRepo,
		districtRepo:    districtRepo,
		subdistrictRepo: subdistrictRepo,
	}
}

func (s *GeographyService) ListCountries(ctx context.Context) ([]domain.Country, error) {
	return s.countryRepo.List(ctx)
}

func (s *GeographyService) ListProvinces(ctx context.Context, countryID uint) ([]domain.Province, error) {
	return s.provinceRepo.ListByCountryID(ctx, countryID)
}

func (s *GeographyService) ListDistricts(ctx context.Context, provinceID uint) ([]domain.District, error) {
	return s.districtRepo.ListByProvinceID(ctx, provinceID)
}

func (s *GeographyService) ListSubdistricts(ctx context.Context, districtID uint) ([]domain.Subdistrict, error) {
	return s.subdistrictRepo.ListByDistrictID(ctx, districtID)
}
