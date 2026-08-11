package domain

import "context"

type UserRepository interface {
	FindByEmail(ctx context.Context, email string) (*User, error)
	FindByEmailWithRole(ctx context.Context, email string) (*User, error)
	FindByIDWithRole(ctx context.Context, id uint) (*User, error)
	Create(ctx context.Context, user *User) error
	List(ctx context.Context) ([]User, error)
	Delete(ctx context.Context, email string) error
	UpdateRole(ctx context.Context, email string, roleID uint) error
}

type SessionRepository interface {
	Create(ctx context.Context, session *Session) error
	FindByTokenID(ctx context.Context, tokenID string) (*Session, error)
	FindByRefreshToken(ctx context.Context, refreshToken string) (*Session, error)
	CountByUserID(ctx context.Context, userID uint) (int64, error)
	ListByUserID(ctx context.Context, userID uint) ([]Session, error)
	UpdateLastActivity(ctx context.Context, tokenID string) error
	Delete(ctx context.Context, tokenID string) error
	DeleteAllByUserID(ctx context.Context, userID uint) error
	DeleteOldestByUserID(ctx context.Context, userID uint) error
	DeleteExpired(ctx context.Context) error
}

type LoginHistoryRepository interface {
	Create(ctx context.Context, entry *LoginHistory) error
	ListByUserID(ctx context.Context, userID uint, limit int) ([]LoginHistory, error)
}

type RoleRepository interface {
	FindByID(ctx context.Context, id uint) (*Role, error)
	FindByName(ctx context.Context, name string) (*Role, error)
	List(ctx context.Context) ([]Role, error)
	Create(ctx context.Context, role *Role) error
	Update(ctx context.Context, role *Role) error
	Delete(ctx context.Context, id uint) error
	SetPermissions(ctx context.Context, roleID uint, permissionIDs []uint) error
	GetPermissionKeys(ctx context.Context, roleID uint) ([]string, error)
}

type PermissionRepository interface {
	List(ctx context.Context) ([]Permission, error)
	FindByIDs(ctx context.Context, ids []uint) ([]Permission, error)
	CreateBatch(ctx context.Context, permissions []Permission) error
}

type FarmerRepository interface {
	FindByID(ctx context.Context, id uint) (*Farmer, error)
	List(ctx context.Context) ([]Farmer, error)
	ListPaginated(ctx context.Context, q PageQuery) ([]Farmer, int64, error)
	Create(ctx context.Context, farmer *Farmer) error
	Update(ctx context.Context, farmer *Farmer) error
	Delete(ctx context.Context, id uint) error
	CountByCodePrefix(ctx context.Context, prefix string) (int64, error)
}

type FarmRepository interface {
	FindByID(ctx context.Context, id uint) (*Farm, error)
	FindByGID(ctx context.Context, gid string) (*Farm, error)
	List(ctx context.Context) ([]Farm, error)
	ListPaginated(ctx context.Context, q PageQuery) ([]Farm, int64, error)
	Create(ctx context.Context, farm *Farm) error
	Update(ctx context.Context, farm *Farm) error
	Delete(ctx context.Context, id uint) error
	CountByGIDPrefix(ctx context.Context, prefix string) (int64, error)
}

type VendorRepository interface {
	FindByID(ctx context.Context, id uint) (*Vendor, error)
	List(ctx context.Context) ([]Vendor, error)
	ListPaginated(ctx context.Context, q PageQuery) ([]Vendor, int64, error)
	Create(ctx context.Context, vendor *Vendor) error
	Update(ctx context.Context, vendor *Vendor) error
	Delete(ctx context.Context, id uint) error
	CountByCodePrefix(ctx context.Context, prefix string) (int64, error)
}

type FactoryRepository interface {
	FindByID(ctx context.Context, id uint) (*Factory, error)
	List(ctx context.Context) ([]Factory, error)
	ListPaginated(ctx context.Context, q PageQuery) ([]Factory, int64, error)
	Create(ctx context.Context, factory *Factory) error
	Update(ctx context.Context, factory *Factory) error
	Delete(ctx context.Context, id uint) error
	CountByCodePrefix(ctx context.Context, prefix string) (int64, error)
}

type AuditTrailRepository interface {
	Create(ctx context.Context, entry *AuditTrail) error
	ListByTable(ctx context.Context, tableName string, recordID uint) ([]AuditTrail, error)
}

type FarmEventRepository interface {
	Create(ctx context.Context, event *FarmEvent) error
	ListByFarmID(ctx context.Context, farmID uint) ([]FarmEvent, error)
	ListRecent(ctx context.Context, limit int) ([]FarmEvent, error)
}

type ApprovalRequestRepository interface {
	Create(ctx context.Context, req *ApprovalRequest) error
	FindByID(ctx context.Context, id uint) (*ApprovalRequest, error)
	ListByStatus(ctx context.Context, status string) ([]ApprovalRequest, error)
	ListByStatusPaginated(ctx context.Context, status string, q PageQuery) ([]ApprovalRequest, int64, error)
	ListByEntity(ctx context.Context, entityType string, entityID uint) ([]ApprovalRequest, error)
	Update(ctx context.Context, req *ApprovalRequest) error
}

type FarmSnapshotRepository interface {
	Create(ctx context.Context, snap *FarmSnapshot) error
	ListByFarmID(ctx context.Context, farmID uint) ([]FarmSnapshot, error)
	LatestVersion(ctx context.Context, farmID uint) (int, error)
}

type CountryRepository interface {
	List(ctx context.Context) ([]Country, error)
	FindByID(ctx context.Context, id uint) (*Country, error)
	Count(ctx context.Context) (int64, error)
	CreateBatch(ctx context.Context, rows []Country) error
}

type ProvinceRepository interface {
	ListByCountryID(ctx context.Context, countryID uint) ([]Province, error)
	FindByID(ctx context.Context, id uint) (*Province, error)
	Count(ctx context.Context) (int64, error)
	CreateBatch(ctx context.Context, rows []Province) error
}

type DistrictRepository interface {
	ListByProvinceID(ctx context.Context, provinceID uint) ([]District, error)
	FindByID(ctx context.Context, id uint) (*District, error)
	Count(ctx context.Context) (int64, error)
	CreateBatch(ctx context.Context, rows []District) error
}

type SubdistrictRepository interface {
	ListByDistrictID(ctx context.Context, districtID uint) ([]Subdistrict, error)
	FindByID(ctx context.Context, id uint) (*Subdistrict, error)
	Count(ctx context.Context) (int64, error)
	CreateBatch(ctx context.Context, rows []Subdistrict) error
}
