package main

import (
	"context"
	"log"
	"strings"
	"time"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"

	"github.com/sta-traceability/backend/internal/config"
	"github.com/sta-traceability/backend/internal/domain"
	"github.com/sta-traceability/backend/internal/handler"
	"github.com/sta-traceability/backend/internal/repository"
	"github.com/sta-traceability/backend/internal/service"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("config: %v", err)
	}

	db, err := gorm.Open(postgres.Open(cfg.DatabaseURL), &gorm.Config{})
	if err != nil {
		log.Fatalf("database: %v", err)
	}

	if err := db.AutoMigrate(&domain.Country{}, &domain.Province{}, &domain.District{}, &domain.Subdistrict{}, &domain.User{}, &domain.Session{}, &domain.LoginHistory{}, &domain.Role{}, &domain.Permission{}, &domain.Farmer{}, &domain.Farm{}, &domain.Vendor{}, &domain.Factory{}, &domain.AuditTrail{}, &domain.FarmEvent{}, &domain.ApprovalRequest{}, &domain.FarmSnapshot{}); err != nil {
		log.Fatalf("migrate: %v", err)
	}

	// Wire repositories
	userRepo := repository.NewPostgresUserRepository(db)
	sessionRepo := repository.NewPostgresSessionRepository(db)
	historyRepo := repository.NewPostgresLoginHistoryRepository(db)
	roleRepo := repository.NewPostgresRoleRepository(db)
	permRepo := repository.NewPostgresPermissionRepository(db)

	// Master data repositories
	farmerRepo := repository.NewPostgresFarmerRepository(db)
	farmRepo := repository.NewPostgresFarmRepository(db)
	vendorRepo := repository.NewPostgresVendorRepository(db)
	factoryRepo := repository.NewPostgresFactoryRepository(db)
	auditRepo := repository.NewPostgresAuditTrailRepository(db)

	// Geography master data repositories (reference tables seeded on startup)
	countryRepo := repository.NewPostgresCountryRepository(db)
	provinceRepo := repository.NewPostgresProvinceRepository(db)
	districtRepo := repository.NewPostgresDistrictRepository(db)
	subdistrictRepo := repository.NewPostgresSubdistrictRepository(db)

	// Farm lifecycle repositories
	farmEventRepo := repository.NewPostgresFarmEventRepository(db)
	approvalRepo := repository.NewPostgresApprovalRequestRepository(db)
	snapshotRepo := repository.NewPostgresFarmSnapshotRepository(db)

	// Seed permissions and roles
	adminRoleID := seedRolesAndPermissions(db, roleRepo, permRepo)

	// Wire services
	authService := service.NewAuthService(userRepo, sessionRepo, historyRepo, roleRepo, cfg.JWTSecret)

	// Seed admin user
	if err := authService.SeedAdmin(context.Background(), cfg.AdminEmail, cfg.AdminPassword, adminRoleID); err != nil {
		log.Fatalf("seed admin: %v", err)
	}

	// Seed geography master data (countries + provinces + districts + subdistricts)
	// from embedded JSON — no-op if tables already have rows.
	geoSeeder := service.NewGeographySeeder(countryRepo, provinceRepo, districtRepo, subdistrictRepo)
	if err := geoSeeder.Seed(context.Background()); err != nil {
		log.Fatalf("seed geography: %v", err)
	}

	_ = sessionRepo.DeleteExpired(context.Background())

	// Cleanup expired sessions every hour
	go func() {
		ticker := time.NewTicker(1 * time.Hour)
		defer ticker.Stop()
		for range ticker.C {
			if err := sessionRepo.DeleteExpired(context.Background()); err != nil {
				log.Printf("session cleanup: %v", err)
			}
		}
	}()

	// Router
	r := gin.Default()
	allowedOrigins := []string{cfg.FrontendURL}
	if cfg.FrontendURL != "http://localhost:3000" {
		allowedOrigins = append(allowedOrigins, "http://localhost:3000")
	}

	r.Use(cors.New(cors.Config{
		AllowOrigins:     allowedOrigins,
		AllowMethods:     []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Content-Type"},
		AllowCredentials: true,
	}))

	authHandler := handler.NewAuthHandler(authService, strings.HasPrefix(cfg.FrontendURL, "https://"))
	roleHandler := handler.NewRoleHandler(roleRepo, permRepo)
	masterDataService := service.NewMasterDataService(farmerRepo, farmRepo, vendorRepo, factoryRepo, auditRepo)
	masterDataHandler := handler.NewMasterDataHandler(masterDataService, farmEventRepo, approvalRepo)

	farmLifecycleService := service.NewFarmLifecycleService(farmRepo, farmEventRepo, approvalRepo, snapshotRepo)
	farmLifecycleHandler := handler.NewFarmLifecycleHandler(farmLifecycleService)

	geographyService := service.NewGeographyService(countryRepo, provinceRepo, districtRepo, subdistrictRepo)
	geographyHandler := handler.NewGeographyHandler(geographyService)

	// Public
	r.POST("/auth/login", authHandler.Login)
	r.POST("/auth/refresh", authHandler.Refresh)

	// Protected
	api := r.Group("/api")
	api.Use(handler.AuthMiddleware(authService))
	{
		api.GET("/me", authHandler.Me)
		api.POST("/logout", authHandler.Logout)

		// Dashboard stats (any authenticated user)
		api.GET("/dashboard/stats", masterDataHandler.GetDashboardStats)

		// Geography reference data (any authenticated user; used by the cascading
		// address picker: country → province → district → subdistrict).
		api.GET("/countries", geographyHandler.ListCountries)
		api.GET("/provinces", geographyHandler.ListProvinces)
		api.GET("/districts", geographyHandler.ListDistricts)
		api.GET("/subdistricts", geographyHandler.ListSubdistricts)

		// User management
		users := api.Group("/users")
		users.Use(handler.RequirePermission(domain.ModuleUsers, domain.ActionRead))
		{
			users.GET("", authHandler.ListUsers)
		}
		usersWrite := api.Group("/users")
		usersWrite.Use(handler.RequirePermission(domain.ModuleUsers, domain.ActionCreate))
		{
			usersWrite.POST("", authHandler.CreateUser)
		}
		usersUpdate := api.Group("/users")
		usersUpdate.Use(handler.RequirePermission(domain.ModuleUsers, domain.ActionUpdate))
		{
			usersUpdate.PUT("/:email", authHandler.UpdateUserRole)
		}
		usersDelete := api.Group("/users")
		usersDelete.Use(handler.RequirePermission(domain.ModuleUsers, domain.ActionDelete))
		{
			usersDelete.DELETE("/:email", authHandler.DeleteUser)
		}

		// Role management
		roles := api.Group("/roles")
		roles.Use(handler.RequirePermission(domain.ModuleRoles, domain.ActionRead))
		{
			roles.GET("", roleHandler.ListRoles)
			roles.GET("/permissions", roleHandler.ListPermissions)
		}
		rolesWrite := api.Group("/roles")
		rolesWrite.Use(handler.RequirePermission(domain.ModuleRoles, domain.ActionCreate))
		{
			rolesWrite.POST("", roleHandler.CreateRole)
		}
		rolesUpdate := api.Group("/roles")
		rolesUpdate.Use(handler.RequirePermission(domain.ModuleRoles, domain.ActionUpdate))
		{
			rolesUpdate.PUT("/:id/permissions", roleHandler.UpdateRolePermissions)
		}
		rolesDeleteGrp := api.Group("/roles")
		rolesDeleteGrp.Use(handler.RequirePermission(domain.ModuleRoles, domain.ActionDelete))
		{
			rolesDeleteGrp.DELETE("/:id", roleHandler.DeleteRole)
		}

		// Session management
		sessions := api.Group("/sessions")
		sessions.Use(handler.RequirePermission(domain.ModuleSessions, domain.ActionRead))
		{
			sessions.GET("/user/:userId", authHandler.ListUserSessions)
			sessions.GET("/history/:userId", authHandler.GetLoginHistory)
		}
		sessionsWrite := api.Group("/sessions")
		sessionsWrite.Use(handler.RequirePermission(domain.ModuleSessions, domain.ActionDelete))
		{
			sessionsWrite.DELETE("/user/:userId", authHandler.RevokeAllSessions)
			sessionsWrite.DELETE("/:tokenId", authHandler.RevokeSession)
		}

		// Master Data - Farm Lifecycle module permission
		farmers := api.Group("/farmers")
		farmers.Use(handler.RequirePermission(domain.ModuleFarmLifecycle, domain.ActionRead))
		{
			farmers.GET("", masterDataHandler.ListFarmers)
			farmers.GET("/:id", masterDataHandler.GetFarmer)
		}
		farmersWrite := api.Group("/farmers")
		farmersWrite.Use(handler.RequirePermission(domain.ModuleFarmLifecycle, domain.ActionCreate))
		{
			farmersWrite.POST("", masterDataHandler.CreateFarmer)
		}
		farmersUpdate := api.Group("/farmers")
		farmersUpdate.Use(handler.RequirePermission(domain.ModuleFarmLifecycle, domain.ActionUpdate))
		{
			farmersUpdate.PUT("/:id", masterDataHandler.UpdateFarmer)
		}
		farmersDelete := api.Group("/farmers")
		farmersDelete.Use(handler.RequirePermission(domain.ModuleFarmLifecycle, domain.ActionDelete))
		{
			farmersDelete.DELETE("/:id", masterDataHandler.DeleteFarmer)
		}

		farms := api.Group("/farms")
		farms.Use(handler.RequirePermission(domain.ModuleFarmLifecycle, domain.ActionRead))
		{
			farms.GET("", masterDataHandler.ListFarms)
			farms.GET("/:id", masterDataHandler.GetFarm)
			farms.GET("/:id/events", farmLifecycleHandler.ListEvents)
			farms.GET("/:id/snapshots", farmLifecycleHandler.ListSnapshots)
			farms.GET("/:id/approvals", farmLifecycleHandler.ListFarmApprovals)
		}
		farmsWrite := api.Group("/farms")
		farmsWrite.Use(handler.RequirePermission(domain.ModuleFarmLifecycle, domain.ActionCreate))
		{
			farmsWrite.POST("", masterDataHandler.CreateFarm)
		}
		farmsUpdate := api.Group("/farms")
		farmsUpdate.Use(handler.RequirePermission(domain.ModuleFarmLifecycle, domain.ActionUpdate))
		{
			farmsUpdate.PUT("/:id", masterDataHandler.UpdateFarm)
			farmsUpdate.POST("/:id/status", farmLifecycleHandler.ChangeStatus)
			farmsUpdate.POST("/:id/events", farmLifecycleHandler.AddEvent)
		}
		farmsDelete := api.Group("/farms")
		farmsDelete.Use(handler.RequirePermission(domain.ModuleFarmLifecycle, domain.ActionDelete))
		{
			farmsDelete.DELETE("/:id", masterDataHandler.DeleteFarm)
		}

		vendors := api.Group("/vendors")
		vendors.Use(handler.RequirePermission(domain.ModuleTraceability, domain.ActionRead))
		{
			vendors.GET("", masterDataHandler.ListVendors)
			vendors.GET("/:id", masterDataHandler.GetVendor)
		}
		vendorsWrite := api.Group("/vendors")
		vendorsWrite.Use(handler.RequirePermission(domain.ModuleTraceability, domain.ActionCreate))
		{
			vendorsWrite.POST("", masterDataHandler.CreateVendor)
		}
		vendorsUpdate := api.Group("/vendors")
		vendorsUpdate.Use(handler.RequirePermission(domain.ModuleTraceability, domain.ActionUpdate))
		{
			vendorsUpdate.PUT("/:id", masterDataHandler.UpdateVendor)
		}
		vendorsDelete := api.Group("/vendors")
		vendorsDelete.Use(handler.RequirePermission(domain.ModuleTraceability, domain.ActionDelete))
		{
			vendorsDelete.DELETE("/:id", masterDataHandler.DeleteVendor)
		}

		factories := api.Group("/factories")
		factories.Use(handler.RequirePermission(domain.ModuleSettings, domain.ActionRead))
		{
			factories.GET("", masterDataHandler.ListFactories)
			factories.GET("/:id", masterDataHandler.GetFactory)
		}
		factoriesWrite := api.Group("/factories")
		factoriesWrite.Use(handler.RequirePermission(domain.ModuleSettings, domain.ActionCreate))
		{
			factoriesWrite.POST("", masterDataHandler.CreateFactory)
		}
		factoriesUpdate := api.Group("/factories")
		factoriesUpdate.Use(handler.RequirePermission(domain.ModuleSettings, domain.ActionUpdate))
		{
			factoriesUpdate.PUT("/:id", masterDataHandler.UpdateFactory)
		}
		factoriesDelete := api.Group("/factories")
		factoriesDelete.Use(handler.RequirePermission(domain.ModuleSettings, domain.ActionDelete))
		{
			factoriesDelete.DELETE("/:id", masterDataHandler.DeleteFactory)
		}

		// Audit trail
		audit := api.Group("/audit")
		audit.Use(handler.RequirePermission(domain.ModuleSettings, domain.ActionRead))
		{
			audit.GET("", masterDataHandler.GetAuditTrail)
		}

		// Approval queue (read for reviewers)
		approvals := api.Group("/approvals")
		approvals.Use(handler.RequirePermission(domain.ModuleFarmLifecycle, domain.ActionRead))
		{
			approvals.GET("", farmLifecycleHandler.ListApprovals)
		}
		// Review requires approve permission
		approvalsReview := api.Group("/approvals")
		approvalsReview.Use(handler.RequirePermission(domain.ModuleFarmLifecycle, domain.ActionApprove))
		{
			approvalsReview.POST("/:id/review", farmLifecycleHandler.ReviewApproval)
		}
	}

	log.Printf("Server on :%s | Admin: %s", cfg.Port, cfg.AdminEmail)
	if err := r.Run(":" + cfg.Port); err != nil {
		log.Fatalf("server: %v", err)
	}
}

func seedRolesAndPermissions(db *gorm.DB, roleRepo *repository.PostgresRoleRepository, permRepo *repository.PostgresPermissionRepository) uint {
	ctx := context.Background()

	// Seed all permissions
	modules := []string{
		domain.ModuleUsers, domain.ModuleFarmLifecycle, domain.ModuleRiskAssessment,
		domain.ModuleYieldQuota, domain.ModuleTraceability, domain.ModuleDueDiligence,
		domain.ModuleSettings, domain.ModuleSessions, domain.ModuleRoles,
	}
	actions := []string{
		domain.ActionCreate, domain.ActionRead, domain.ActionUpdate,
		domain.ActionDelete, domain.ActionApprove, domain.ActionReject,
		domain.ActionExport, domain.ActionImport,
	}

	for _, m := range modules {
		for _, a := range actions {
			var count int64
			db.Model(&domain.Permission{}).Where("module = ? AND action = ?", m, a).Count(&count)
			if count == 0 {
				db.Create(&domain.Permission{Module: m, Action: a, Description: m + ":" + a})
			}
		}
	}
	// Add wildcard permission
	var count int64
	db.Model(&domain.Permission{}).Where("module = ? AND action = ?", "*", "*").Count(&count)
	if count == 0 {
		db.Create(&domain.Permission{Module: "*", Action: "*", Description: "Full access (superadmin)"})
	}

	// Seed admin role with wildcard
	adminRole, _ := roleRepo.FindByName(ctx, "admin")
	if adminRole == nil {
		adminRole = &domain.Role{Name: "admin", Description: "Full system access"}
		db.Create(adminRole)
	}
	var wildcardPerm domain.Permission
	db.Where("module = ? AND action = ?", "*", "*").First(&wildcardPerm)
	db.Model(adminRole).Association("Permissions").Replace([]domain.Permission{wildcardPerm})

	// Seed viewer role with all read permissions
	viewerRole, _ := roleRepo.FindByName(ctx, "viewer")
	if viewerRole == nil {
		viewerRole = &domain.Role{Name: "viewer", Description: "Read-only access"}
		db.Create(viewerRole)
	}
	var readPerms []domain.Permission
	db.Where("action = ?", domain.ActionRead).Find(&readPerms)
	db.Model(viewerRole).Association("Permissions").Replace(readPerms)

	// Seed reviewer role
	reviewerRole, _ := roleRepo.FindByName(ctx, "reviewer")
	if reviewerRole == nil {
		reviewerRole = &domain.Role{Name: "reviewer", Description: "Can review and verify data"}
		db.Create(reviewerRole)
	}
	var reviewerPerms []domain.Permission
	db.Where("action = ? AND module IN ?", domain.ActionRead, []string{domain.ModuleFarmLifecycle, domain.ModuleRiskAssessment, domain.ModuleTraceability}).Find(&reviewerPerms)
	db.Model(reviewerRole).Association("Permissions").Replace(reviewerPerms)

	// Seed approver role
	approverRole, _ := roleRepo.FindByName(ctx, "approver")
	if approverRole == nil {
		approverRole = &domain.Role{Name: "approver", Description: "Can approve workflow items"}
		db.Create(approverRole)
	}
	var approverPerms []domain.Permission
	db.Where("(action = ? OR action = ?) AND module IN ?", domain.ActionRead, domain.ActionApprove, []string{domain.ModuleFarmLifecycle, domain.ModuleRiskAssessment, domain.ModuleTraceability}).Find(&approverPerms)
	db.Model(approverRole).Association("Permissions").Replace(approverPerms)

	// Seed assessor role
	assessorRole, _ := roleRepo.FindByName(ctx, "assessor")
	if assessorRole == nil {
		assessorRole = &domain.Role{Name: "assessor", Description: "Can perform risk assessments"}
		db.Create(assessorRole)
	}
	var assessorPerms []domain.Permission
	db.Where("module = ? AND action IN ?", domain.ModuleRiskAssessment, []string{domain.ActionCreate, domain.ActionRead, domain.ActionUpdate}).Find(&assessorPerms)
	db.Model(assessorRole).Association("Permissions").Replace(assessorPerms)

	return adminRole.ID
}
