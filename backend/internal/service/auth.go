package service

import (
	"context"
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"

	"github.com/sta-traceability/backend/internal/domain"
)

type AuthService struct {
	userRepo    domain.UserRepository
	sessionRepo domain.SessionRepository
	historyRepo domain.LoginHistoryRepository
	roleRepo    domain.RoleRepository
	jwtSecret   string
}

func NewAuthService(
	userRepo domain.UserRepository,
	sessionRepo domain.SessionRepository,
	historyRepo domain.LoginHistoryRepository,
	roleRepo domain.RoleRepository,
	jwtSecret string,
) *AuthService {
	return &AuthService{
		userRepo:    userRepo,
		sessionRepo: sessionRepo,
		historyRepo: historyRepo,
		roleRepo:    roleRepo,
		jwtSecret:   jwtSecret,
	}
}

type Claims struct {
	UserID      uint     `json:"user_id"`
	Email       string   `json:"email"`
	Name        string   `json:"name"`
	RoleName    string   `json:"role"`
	Permissions []string `json:"permissions"`
	TokenID     string   `json:"jti"`
	jwt.RegisteredClaims
}

type LoginInput struct {
	Email     string
	Password  string
	IPAddress string
	UserAgent string
}

func (s *AuthService) Login(ctx context.Context, input LoginInput) (string, string, *domain.User, error) {
	user, err := s.userRepo.FindByEmailWithRole(ctx, input.Email)
	if err != nil {
		return "", "", nil, fmt.Errorf("login: %w", err)
	}
	if user == nil {
		s.recordLogin(ctx, 0, input.Email, input.IPAddress, input.UserAgent, false, "user not found")
		return "", "", nil, domain.ErrInvalidCredentials
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(input.Password)); err != nil {
		s.recordLogin(ctx, user.ID, input.Email, input.IPAddress, input.UserAgent, false, "wrong password")
		return "", "", nil, domain.ErrInvalidCredentials
	}

	// Session limit
	count, err := s.sessionRepo.CountByUserID(ctx, user.ID)
	if err != nil {
		return "", "", nil, fmt.Errorf("counting sessions: %w", err)
	}
	if count >= int64(domain.MaxSessionsPerUser) {
		_ = s.sessionRepo.DeleteOldestByUserID(ctx, user.ID)
	}

	// Get permission keys for JWT
	permissions, err := s.roleRepo.GetPermissionKeys(ctx, user.RoleID)
	if err != nil {
		return "", "", nil, fmt.Errorf("loading permissions: %w", err)
	}

	tokenID := uuid.NewString()
	refreshToken := uuid.NewString()

	accessToken, err := s.issueJWT(user, tokenID, permissions)
	if err != nil {
		return "", "", nil, fmt.Errorf("issuing token: %w", err)
	}

	session := &domain.Session{
		UserID:         user.ID,
		TokenID:        tokenID,
		RefreshToken:   refreshToken,
		IPAddress:      input.IPAddress,
		UserAgent:      input.UserAgent,
		LastActivityAt: time.Now(),
		ExpiresAt:      time.Now().Add(domain.RefreshTokenExpiry),
	}
	if err := s.sessionRepo.Create(ctx, session); err != nil {
		return "", "", nil, fmt.Errorf("creating session: %w", err)
	}

	s.recordLogin(ctx, user.ID, input.Email, input.IPAddress, input.UserAgent, true, "")
	return accessToken, refreshToken, user, nil
}

func (s *AuthService) ValidateSession(ctx context.Context, claims *Claims, ipAddress string) error {
	session, err := s.sessionRepo.FindByTokenID(ctx, claims.TokenID)
	if err != nil {
		return fmt.Errorf("finding session: %w", err)
	}
	if session == nil {
		return domain.ErrSessionNotFound
	}
	if time.Now().After(session.ExpiresAt) {
		_ = s.sessionRepo.Delete(ctx, claims.TokenID)
		return domain.ErrSessionExpired
	}
	if time.Since(session.LastActivityAt) > domain.SessionIdleTimeout {
		_ = s.sessionRepo.Delete(ctx, claims.TokenID)
		return domain.ErrSessionExpired
	}
	if session.IPAddress != ipAddress {
		fmt.Printf("[DEBUG] IP mismatch — session: %s | request: %s | tokenID: %s\n", session.IPAddress, ipAddress, claims.TokenID)
		return domain.ErrSessionIPMismatch
	}
	_ = s.sessionRepo.UpdateLastActivity(ctx, claims.TokenID)
	return nil
}

func (s *AuthService) Logout(ctx context.Context, tokenID string) error {
	return s.sessionRepo.Delete(ctx, tokenID)
}

func (s *AuthService) RefreshSession(ctx context.Context, refreshToken string) (string, error) {
	session, err := s.sessionRepo.FindByRefreshToken(ctx, refreshToken)
	if err != nil {
		return "", fmt.Errorf("finding session: %w", err)
	}
	if session == nil {
		return "", domain.ErrSessionNotFound
	}
	if time.Now().After(session.ExpiresAt) {
		_ = s.sessionRepo.Delete(ctx, session.TokenID)
		return "", domain.ErrSessionExpired
	}

	user, err := s.userRepo.FindByIDWithRole(ctx, session.UserID)
	if err != nil {
		return "", fmt.Errorf("finding user: %w", err)
	}
	if user == nil {
		return "", domain.ErrUserNotFound
	}

	permissions, err := s.roleRepo.GetPermissionKeys(ctx, user.RoleID)
	if err != nil {
		return "", fmt.Errorf("loading permissions: %w", err)
	}

	accessToken, err := s.issueJWT(user, session.TokenID, permissions)
	if err != nil {
		return "", fmt.Errorf("issuing token: %w", err)
	}

	_ = s.sessionRepo.UpdateLastActivity(ctx, session.TokenID)
	return accessToken, nil
}

func (s *AuthService) GetCurrentUser(ctx context.Context, email string) (*domain.User, error) {
	user, err := s.userRepo.FindByEmailWithRole(ctx, email)
	if err != nil {
		return nil, fmt.Errorf("get current user: %w", err)
	}
	if user == nil {
		return nil, domain.ErrUserNotFound
	}
	return user, nil
}

func (s *AuthService) CreateUser(ctx context.Context, req domain.CreateUserRequest) (*domain.User, error) {
	existing, err := s.userRepo.FindByEmail(ctx, req.Email)
	if err != nil {
		return nil, fmt.Errorf("checking existing user: %w", err)
	}
	if existing != nil {
		return nil, domain.ErrUserAlreadyExists
	}

	hashed, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, fmt.Errorf("hashing password: %w", err)
	}

	user := &domain.User{
		Email:    req.Email,
		Name:     req.Name,
		RoleID:   req.RoleID,
		Password: string(hashed),
	}
	if err := s.userRepo.Create(ctx, user); err != nil {
		return nil, fmt.Errorf("creating user: %w", err)
	}
	return user, nil
}

func (s *AuthService) ListUsers(ctx context.Context) ([]domain.User, error) {
	return s.userRepo.List(ctx)
}

func (s *AuthService) DeleteUser(ctx context.Context, email string) error {
	return s.userRepo.Delete(ctx, email)
}

func (s *AuthService) UpdateUserRole(ctx context.Context, email string, roleID uint) (*domain.User, error) {
	if err := s.userRepo.UpdateRole(ctx, email, roleID); err != nil {
		return nil, fmt.Errorf("updating user role: %w", err)
	}
	return s.userRepo.FindByEmailWithRole(ctx, email)
}

// --- Session admin ---

func (s *AuthService) ListUserSessions(ctx context.Context, userID uint) ([]domain.Session, error) {
	return s.sessionRepo.ListByUserID(ctx, userID)
}

func (s *AuthService) RevokeAllSessions(ctx context.Context, userID uint) error {
	return s.sessionRepo.DeleteAllByUserID(ctx, userID)
}

func (s *AuthService) RevokeSession(ctx context.Context, tokenID string) error {
	return s.sessionRepo.Delete(ctx, tokenID)
}

func (s *AuthService) GetLoginHistory(ctx context.Context, userID uint) ([]domain.LoginHistory, error) {
	return s.historyRepo.ListByUserID(ctx, userID, 50)
}

// --- Token ---

func (s *AuthService) ValidateToken(tokenStr string) (*Claims, error) {
	claims := &Claims{}
	token, err := jwt.ParseWithClaims(tokenStr, claims, func(t *jwt.Token) (interface{}, error) {
		return []byte(s.jwtSecret), nil
	})
	if err != nil || !token.Valid {
		return nil, domain.ErrTokenInvalid
	}
	return claims, nil
}

func (s *AuthService) SeedAdmin(ctx context.Context, email, password string, roleID uint) error {
	existing, err := s.userRepo.FindByEmail(ctx, email)
	if err != nil {
		return fmt.Errorf("seed admin check: %w", err)
	}
	if existing != nil {
		return nil
	}
	hashed, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return fmt.Errorf("seed admin hash: %w", err)
	}
	return s.userRepo.Create(ctx, &domain.User{
		Email:    email,
		Name:     "Administrator",
		RoleID:   roleID,
		Password: string(hashed),
	})
}

func (s *AuthService) issueJWT(user *domain.User, tokenID string, permissions []string) (string, error) {
	claims := &Claims{
		UserID:      user.ID,
		Email:       user.Email,
		Name:        user.Name,
		RoleName:    user.Role.Name,
		Permissions: permissions,
		TokenID:     tokenID,
		RegisteredClaims: jwt.RegisteredClaims{
			ID:        tokenID,
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(domain.AccessTokenExpiry)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
		},
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(s.jwtSecret))
}

func (s *AuthService) recordLogin(ctx context.Context, userID uint, email, ip, ua string, success bool, reason string) {
	_ = s.historyRepo.Create(ctx, &domain.LoginHistory{
		UserID:    userID,
		Email:     email,
		IPAddress: ip,
		UserAgent: ua,
		Success:   success,
		Reason:    reason,
	})
}
