package service

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/sta-traceability/backend/internal/domain"
)

type MasterDataService struct {
	farmerRepo  domain.FarmerRepository
	farmRepo    domain.FarmRepository
	vendorRepo  domain.VendorRepository
	factoryRepo domain.FactoryRepository
	auditRepo   domain.AuditTrailRepository
}

func NewMasterDataService(
	farmerRepo domain.FarmerRepository,
	farmRepo domain.FarmRepository,
	vendorRepo domain.VendorRepository,
	factoryRepo domain.FactoryRepository,
	auditRepo domain.AuditTrailRepository,
) *MasterDataService {
	return &MasterDataService{
		farmerRepo:  farmerRepo,
		farmRepo:    farmRepo,
		vendorRepo:  vendorRepo,
		factoryRepo: factoryRepo,
		auditRepo:   auditRepo,
	}
}

func (s *MasterDataService) audit(ctx context.Context, table string, recordID uint, action string, oldVal, newVal interface{}, userID uint, userEmail string) {
	old, _ := json.Marshal(oldVal)
	new_, _ := json.Marshal(newVal)
	_ = s.auditRepo.Create(ctx, &domain.AuditTrail{
		EntityName: table,
		RecordID:   recordID,
		Action:     action,
		OldValue:   string(old),
		NewValue:   string(new_),
		UserID:     userID,
		UserEmail:  userEmail,
		CreatedAt:  time.Now(),
	})
}

// --- Farmer ---

func (s *MasterDataService) ListFarmers(ctx context.Context) ([]domain.Farmer, error) {
	return s.farmerRepo.List(ctx)
}

func (s *MasterDataService) ListFarmersPaginated(ctx context.Context, q domain.PageQuery) ([]domain.Farmer, domain.PageMeta, error) {
	q = domain.NormalizePageQuery(q)
	rows, total, err := s.farmerRepo.ListPaginated(ctx, q)
	if err != nil {
		return nil, domain.PageMeta{}, err
	}
	return rows, domain.NewPageMeta(total, q), nil
}

func (s *MasterDataService) GetFarmer(ctx context.Context, id uint) (*domain.Farmer, error) {
	f, err := s.farmerRepo.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if f == nil {
		return nil, domain.ErrFarmerNotFound
	}
	return f, nil
}

func (s *MasterDataService) generateFarmerCode(ctx context.Context) (string, error) {
	prefix := fmt.Sprintf("FR-%d-", time.Now().Year())
	count, err := s.farmerRepo.CountByCodePrefix(ctx, prefix)
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("%s%06d", prefix, count+1), nil
}

func (s *MasterDataService) CreateFarmer(ctx context.Context, req domain.CreateFarmerRequest, userID uint, userEmail string) (*domain.Farmer, error) {
	code, err := s.generateFarmerCode(ctx)
	if err != nil {
		return nil, err
	}
	farmer := &domain.Farmer{
		FarmerCode:    code,
		CitizenID:     req.CitizenID,
		FirstName:     req.FirstName,
		LastName:      req.LastName,
		Phone:         req.Phone,
		SubdistrictID: req.SubdistrictID,
	}
	if err := s.farmerRepo.Create(ctx, farmer); err != nil {
		return nil, err
	}
	s.audit(ctx, "mt_farmers", farmer.ID, "create", nil, farmer, userID, userEmail)
	return farmer, nil
}

func (s *MasterDataService) UpdateFarmer(ctx context.Context, id uint, req domain.UpdateFarmerRequest, userID uint, userEmail string) (*domain.Farmer, error) {
	farmer, err := s.farmerRepo.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if farmer == nil {
		return nil, domain.ErrFarmerNotFound
	}
	old := *farmer
	if req.FirstName != nil {
		farmer.FirstName = *req.FirstName
	}
	if req.LastName != nil {
		farmer.LastName = *req.LastName
	}
	if req.Phone != nil {
		farmer.Phone = *req.Phone
	}
	if req.SubdistrictID != nil {
		farmer.SubdistrictID = req.SubdistrictID
	}
	if err := s.farmerRepo.Update(ctx, farmer); err != nil {
		return nil, err
	}
	s.audit(ctx, "mt_farmers", farmer.ID, "update", old, farmer, userID, userEmail)
	return farmer, nil
}

func (s *MasterDataService) DeleteFarmer(ctx context.Context, id uint, userID uint, userEmail string) error {
	farmer, err := s.farmerRepo.FindByID(ctx, id)
	if err != nil {
		return err
	}
	if farmer == nil {
		return domain.ErrFarmerNotFound
	}
	if err := s.farmerRepo.Delete(ctx, id); err != nil {
		return err
	}
	s.audit(ctx, "mt_farmers", id, "delete", farmer, nil, userID, userEmail)
	return nil
}

// --- Farm ---

func (s *MasterDataService) ListFarms(ctx context.Context) ([]domain.Farm, error) {
	return s.farmRepo.List(ctx)
}

func (s *MasterDataService) ListFarmsPaginated(ctx context.Context, q domain.PageQuery) ([]domain.Farm, domain.PageMeta, error) {
	q = domain.NormalizePageQuery(q)
	rows, total, err := s.farmRepo.ListPaginated(ctx, q)
	if err != nil {
		return nil, domain.PageMeta{}, err
	}
	return rows, domain.NewPageMeta(total, q), nil
}

func (s *MasterDataService) GetFarm(ctx context.Context, id uint) (*domain.Farm, error) {
	f, err := s.farmRepo.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if f == nil {
		return nil, domain.ErrFarmNotFound
	}
	return f, nil
}

// generateFarmGID auto-generates a Farm GID in the FM-YYYY-NNNNNN format,
// matching the auto-code pattern used for farmers/vendors/factories. The GID
// column keeps its historical name (Geometry ID from GIS) for backward
// compatibility, but is now a system-issued identifier rather than a
// user-supplied one.
func (s *MasterDataService) generateFarmGID(ctx context.Context) (string, error) {
	prefix := fmt.Sprintf("FM-%d-", time.Now().Year())
	count, err := s.farmRepo.CountByGIDPrefix(ctx, prefix)
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("%s%06d", prefix, count+1), nil
}

func (s *MasterDataService) CreateFarm(ctx context.Context, req domain.CreateFarmRequest, userID uint, userEmail string) (*domain.Farm, error) {
	gid, err := s.generateFarmGID(ctx)
	if err != nil {
		return nil, err
	}
	farm := &domain.Farm{
		GID:           gid,
		FarmerID:      req.FarmerID,
		AreaRai:       req.AreaRai,
		Latitude:      req.Latitude,
		Longitude:     req.Longitude,
		Polygon:       req.Polygon,
		SubdistrictID: req.SubdistrictID,
		Status:        domain.FarmStatusDraft,
	}
	if err := s.farmRepo.Create(ctx, farm); err != nil {
		return nil, err
	}
	s.audit(ctx, "mt_farms", farm.ID, "create", nil, farm, userID, userEmail)
	return farm, nil
}

func (s *MasterDataService) UpdateFarm(ctx context.Context, id uint, req domain.UpdateFarmRequest, userID uint, userEmail string) (*domain.Farm, error) {
	farm, err := s.farmRepo.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if farm == nil {
		return nil, domain.ErrFarmNotFound
	}
	old := *farm
	if req.AreaRai != nil {
		farm.AreaRai = *req.AreaRai
	}
	if req.Latitude != nil {
		farm.Latitude = req.Latitude
	}
	if req.Longitude != nil {
		farm.Longitude = req.Longitude
	}
	if req.Polygon != nil {
		farm.Polygon = *req.Polygon
	}
	if req.SubdistrictID != nil {
		farm.SubdistrictID = req.SubdistrictID
	}
	if req.Status != nil {
		farm.Status = *req.Status
	}
	if req.RiskLevel != nil {
		farm.RiskLevel = *req.RiskLevel
	}
	if err := s.farmRepo.Update(ctx, farm); err != nil {
		return nil, err
	}
	s.audit(ctx, "mt_farms", farm.ID, "update", old, farm, userID, userEmail)
	return farm, nil
}

func (s *MasterDataService) DeleteFarm(ctx context.Context, id uint, userID uint, userEmail string) error {
	farm, err := s.farmRepo.FindByID(ctx, id)
	if err != nil {
		return err
	}
	if farm == nil {
		return domain.ErrFarmNotFound
	}
	if err := s.farmRepo.Delete(ctx, id); err != nil {
		return err
	}
	s.audit(ctx, "mt_farms", id, "delete", farm, nil, userID, userEmail)
	return nil
}

// --- Vendor ---

func (s *MasterDataService) ListVendors(ctx context.Context) ([]domain.Vendor, error) {
	return s.vendorRepo.List(ctx)
}

func (s *MasterDataService) ListVendorsPaginated(ctx context.Context, q domain.PageQuery) ([]domain.Vendor, domain.PageMeta, error) {
	q = domain.NormalizePageQuery(q)
	rows, total, err := s.vendorRepo.ListPaginated(ctx, q)
	if err != nil {
		return nil, domain.PageMeta{}, err
	}
	return rows, domain.NewPageMeta(total, q), nil
}

func (s *MasterDataService) GetVendor(ctx context.Context, id uint) (*domain.Vendor, error) {
	v, err := s.vendorRepo.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if v == nil {
		return nil, domain.ErrVendorNotFound
	}
	return v, nil
}

func (s *MasterDataService) generateVendorCode(ctx context.Context) (string, error) {
	prefix := fmt.Sprintf("VN-%d-", time.Now().Year())
	count, err := s.vendorRepo.CountByCodePrefix(ctx, prefix)
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("%s%06d", prefix, count+1), nil
}

func (s *MasterDataService) CreateVendor(ctx context.Context, req domain.CreateVendorRequest, userID uint, userEmail string) (*domain.Vendor, error) {
	code, err := s.generateVendorCode(ctx)
	if err != nil {
		return nil, err
	}
	vendor := &domain.Vendor{
		VendorCode:    code,
		Name:          req.Name,
		Type:          req.Type,
		SubdistrictID: req.SubdistrictID,
		FactoryID:     req.FactoryID,
	}
	if err := s.vendorRepo.Create(ctx, vendor); err != nil {
		return nil, err
	}
	s.audit(ctx, "mt_vendors", vendor.ID, "create", nil, vendor, userID, userEmail)
	return vendor, nil
}

func (s *MasterDataService) UpdateVendor(ctx context.Context, id uint, req domain.UpdateVendorRequest, userID uint, userEmail string) (*domain.Vendor, error) {
	vendor, err := s.vendorRepo.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if vendor == nil {
		return nil, domain.ErrVendorNotFound
	}
	old := *vendor
	if req.Name != nil {
		vendor.Name = *req.Name
	}
	if req.Type != nil {
		vendor.Type = *req.Type
	}
	if req.SubdistrictID != nil {
		vendor.SubdistrictID = req.SubdistrictID
	}
	if req.FactoryID != nil {
		vendor.FactoryID = req.FactoryID
	}
	if err := s.vendorRepo.Update(ctx, vendor); err != nil {
		return nil, err
	}
	s.audit(ctx, "mt_vendors", vendor.ID, "update", old, vendor, userID, userEmail)
	return vendor, nil
}

func (s *MasterDataService) DeleteVendor(ctx context.Context, id uint, userID uint, userEmail string) error {
	vendor, err := s.vendorRepo.FindByID(ctx, id)
	if err != nil {
		return err
	}
	if vendor == nil {
		return domain.ErrVendorNotFound
	}
	if err := s.vendorRepo.Delete(ctx, id); err != nil {
		return err
	}
	s.audit(ctx, "mt_vendors", id, "delete", vendor, nil, userID, userEmail)
	return nil
}

// --- Factory ---

func (s *MasterDataService) ListFactories(ctx context.Context) ([]domain.Factory, error) {
	return s.factoryRepo.List(ctx)
}

func (s *MasterDataService) ListFactoriesPaginated(ctx context.Context, q domain.PageQuery) ([]domain.Factory, domain.PageMeta, error) {
	q = domain.NormalizePageQuery(q)
	rows, total, err := s.factoryRepo.ListPaginated(ctx, q)
	if err != nil {
		return nil, domain.PageMeta{}, err
	}
	return rows, domain.NewPageMeta(total, q), nil
}

func (s *MasterDataService) GetFactory(ctx context.Context, id uint) (*domain.Factory, error) {
	f, err := s.factoryRepo.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if f == nil {
		return nil, domain.ErrFactoryNotFound
	}
	return f, nil
}

func (s *MasterDataService) generateFactoryCode(ctx context.Context) (string, error) {
	prefix := fmt.Sprintf("FC-%d-", time.Now().Year())
	count, err := s.factoryRepo.CountByCodePrefix(ctx, prefix)
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("%s%06d", prefix, count+1), nil
}

func (s *MasterDataService) CreateFactory(ctx context.Context, req domain.CreateFactoryRequest, userID uint, userEmail string) (*domain.Factory, error) {
	code, err := s.generateFactoryCode(ctx)
	if err != nil {
		return nil, err
	}
	factory := &domain.Factory{
		Code:          code,
		Name:          req.Name,
		SubdistrictID: req.SubdistrictID,
	}
	if err := s.factoryRepo.Create(ctx, factory); err != nil {
		return nil, err
	}
	s.audit(ctx, "mt_factories", factory.ID, "create", nil, factory, userID, userEmail)
	return factory, nil
}

func (s *MasterDataService) UpdateFactory(ctx context.Context, id uint, req domain.UpdateFactoryRequest, userID uint, userEmail string) (*domain.Factory, error) {
	factory, err := s.factoryRepo.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if factory == nil {
		return nil, domain.ErrFactoryNotFound
	}
	old := *factory
	if req.Name != nil {
		factory.Name = *req.Name
	}
	if req.SubdistrictID != nil {
		factory.SubdistrictID = req.SubdistrictID
	}
	if err := s.factoryRepo.Update(ctx, factory); err != nil {
		return nil, err
	}
	s.audit(ctx, "mt_factories", factory.ID, "update", old, factory, userID, userEmail)
	return factory, nil
}

func (s *MasterDataService) DeleteFactory(ctx context.Context, id uint, userID uint, userEmail string) error {
	factory, err := s.factoryRepo.FindByID(ctx, id)
	if err != nil {
		return err
	}
	if factory == nil {
		return domain.ErrFactoryNotFound
	}
	if err := s.factoryRepo.Delete(ctx, id); err != nil {
		return err
	}
	s.audit(ctx, "mt_factories", id, "delete", factory, nil, userID, userEmail)
	return nil
}

// --- Audit ---

func (s *MasterDataService) GetAuditTrail(ctx context.Context, tableName string, recordID uint) ([]domain.AuditTrail, error) {
	return s.auditRepo.ListByTable(ctx, tableName, recordID)
}

// --- Dashboard ---

type FarmMapPoint struct {
	ID        uint     `json:"id"`
	GID       string   `json:"gid"`
	Latitude  *float64 `json:"latitude"`
	Longitude *float64 `json:"longitude"`
	Status    string   `json:"status"`
	RiskLevel string   `json:"risk_level"`
}

type DashboardStats struct {
	TotalFarms          int              `json:"total_farms"`
	ActiveRubber        int              `json:"active_rubber"`
	PendingVerification int              `json:"pending_verification"`
	HighRisk            int              `json:"high_risk"`
	NonRubber           int              `json:"non_rubber"`
	PendingApprovals    int              `json:"pending_approvals"`
	ByStatus            map[string]int   `json:"by_status"`
	ByRisk              map[string]int   `json:"by_risk"`
	RecentEvents        []domain.FarmEvent `json:"recent_events"`
	FarmsWithCoords     []FarmMapPoint   `json:"farms_with_coords"`
}

func (s *MasterDataService) GetDashboardStats(ctx context.Context, eventRepo domain.FarmEventRepository, approvalRepo domain.ApprovalRequestRepository) (*DashboardStats, error) {
	farms, err := s.farmRepo.List(ctx)
	if err != nil {
		return nil, err
	}

	stats := &DashboardStats{
		ByStatus:        make(map[string]int),
		ByRisk:          make(map[string]int),
		FarmsWithCoords: []FarmMapPoint{},
		RecentEvents:    []domain.FarmEvent{},
	}

	activeStatuses := map[string]bool{
		domain.FarmStatusActive:       true,
		domain.FarmStatusYoungRubber:  true,
		domain.FarmStatusMatureRubber: true,
	}

	for _, f := range farms {
		stats.TotalFarms++
		stats.ByStatus[f.Status]++
		stats.ByRisk[f.RiskLevel]++

		if activeStatuses[f.Status] {
			stats.ActiveRubber++
		}
		if f.Status == domain.FarmStatusPendingVerify {
			stats.PendingVerification++
		}
		if f.Status == domain.FarmStatusNonRubber {
			stats.NonRubber++
		}
		if f.RiskLevel == "high" {
			stats.HighRisk++
		}
		if f.Latitude != nil && f.Longitude != nil {
			stats.FarmsWithCoords = append(stats.FarmsWithCoords, FarmMapPoint{
				ID:        f.ID,
				GID:       f.GID,
				Latitude:  f.Latitude,
				Longitude: f.Longitude,
				Status:    f.Status,
				RiskLevel: f.RiskLevel,
			})
		}
	}

	// Pending approvals count
	pendingApprovals, err := approvalRepo.ListByStatus(ctx, domain.ApprovalStatusPending)
	if err == nil {
		stats.PendingApprovals = len(pendingApprovals)
	}

	// Recent events (all farms, latest 10)
	recentEvents, err := eventRepo.ListRecent(ctx, 10)
	if err == nil {
		stats.RecentEvents = recentEvents
	} else {
		stats.RecentEvents = []domain.FarmEvent{}
	}

	return stats, nil
}
