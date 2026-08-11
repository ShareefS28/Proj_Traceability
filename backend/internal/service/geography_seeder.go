package service

import (
	"context"
	_ "embed"
	"encoding/json"
	"fmt"

	"github.com/sta-traceability/backend/internal/domain"
)

//go:embed geodata/countries.json
var geoCountriesJSON []byte

//go:embed geodata/provinces.json
var geoProvincesJSON []byte

//go:embed geodata/districts.json
var geoDistrictsJSON []byte

//go:embed geodata/subdistricts.json
var geoSubdistrictsJSON []byte

// GeographySeeder loads the embedded countries / provinces / districts /
// subdistricts JSON files into the database on first startup. Each table is
// seeded independently and is a no-op if the table already contains rows,
// so subsequent restarts do not overwrite user modifications or re-insert
// duplicates.
type GeographySeeder struct {
	countries     domain.CountryRepository
	provinces     domain.ProvinceRepository
	districts     domain.DistrictRepository
	subdistricts  domain.SubdistrictRepository
}

func NewGeographySeeder(
	countries domain.CountryRepository,
	provinces domain.ProvinceRepository,
	districts domain.DistrictRepository,
	subdistricts domain.SubdistrictRepository,
) *GeographySeeder {
	return &GeographySeeder{
		countries:    countries,
		provinces:    provinces,
		districts:    districts,
		subdistricts: subdistricts,
	}
}

// Seed loads all embedded geography data. Callers should invoke once at
// startup. Errors during unmarshal or insert are returned as-is; the caller
// decides whether to panic (fail-fast on empty DB) or log and continue.
func (s *GeographySeeder) Seed(ctx context.Context) error {
	if err := s.seedCountries(ctx); err != nil {
		return fmt.Errorf("seed countries: %w", err)
	}
	if err := s.seedProvinces(ctx); err != nil {
		return fmt.Errorf("seed provinces: %w", err)
	}
	if err := s.seedDistricts(ctx); err != nil {
		return fmt.Errorf("seed districts: %w", err)
	}
	if err := s.seedSubdistricts(ctx); err != nil {
		return fmt.Errorf("seed subdistricts: %w", err)
	}
	return nil
}

func (s *GeographySeeder) seedCountries(ctx context.Context) error {
	n, err := s.countries.Count(ctx)
	if err != nil {
		return err
	}
	if n > 0 {
		return nil
	}
	var rows []domain.Country
	if err := json.Unmarshal(geoCountriesJSON, &rows); err != nil {
		return err
	}
	return s.countries.CreateBatch(ctx, rows)
}

func (s *GeographySeeder) seedProvinces(ctx context.Context) error {
	n, err := s.provinces.Count(ctx)
	if err != nil {
		return err
	}
	if n > 0 {
		return nil
	}
	var rows []domain.Province
	if err := json.Unmarshal(geoProvincesJSON, &rows); err != nil {
		return err
	}
	return s.provinces.CreateBatch(ctx, rows)
}

func (s *GeographySeeder) seedDistricts(ctx context.Context) error {
	n, err := s.districts.Count(ctx)
	if err != nil {
		return err
	}
	if n > 0 {
		return nil
	}
	var rows []domain.District
	if err := json.Unmarshal(geoDistrictsJSON, &rows); err != nil {
		return err
	}
	return s.districts.CreateBatch(ctx, rows)
}

func (s *GeographySeeder) seedSubdistricts(ctx context.Context) error {
	n, err := s.subdistricts.Count(ctx)
	if err != nil {
		return err
	}
	if n > 0 {
		return nil
	}
	var rows []domain.Subdistrict
	if err := json.Unmarshal(geoSubdistrictsJSON, &rows); err != nil {
		return err
	}
	return s.subdistricts.CreateBatch(ctx, rows)
}
