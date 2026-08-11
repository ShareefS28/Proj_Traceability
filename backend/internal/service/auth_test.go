package service

import (
	"context"
	"testing"
	"time"

	"golang.org/x/crypto/bcrypt"

	"github.com/sta-traceability/backend/internal/domain"
)

// --- Mocks ---

type mockUserRepo struct {
	users map[string]*domain.User
}

func (m *mockUserRepo) FindByEmail(_ context.Context, email string) (*domain.User, error) {
	return m.users[email], nil
}
func (m *mockUserRepo) FindByEmailWithRole(_ context.Context, email string) (*domain.User, error) {
	return m.users[email], nil
}
func (m *mockUserRepo) FindByIDWithRole(_ context.Context, id uint) (*domain.User, error) {
	for _, u := range m.users {
		if u.ID == id {
			return u, nil
		}
	}
	return nil, nil
}
func (m *mockUserRepo) Create(_ context.Context, user *domain.User) error {
	m.users[user.Email] = user
	return nil
}
func (m *mockUserRepo) List(_ context.Context) ([]domain.User, error)            { return nil, nil }
func (m *mockUserRepo) Delete(_ context.Context, _ string) error                  { return nil }
func (m *mockUserRepo) UpdateRole(_ context.Context, _ string, _ uint) error      { return nil }

type mockSessionRepo struct {
	sessions []*domain.Session
}

func (m *mockSessionRepo) Create(_ context.Context, s *domain.Session) error {
	m.sessions = append(m.sessions, s)
	return nil
}
func (m *mockSessionRepo) FindByTokenID(_ context.Context, tokenID string) (*domain.Session, error) {
	for _, s := range m.sessions {
		if s.TokenID == tokenID {
			return s, nil
		}
	}
	return nil, nil
}
func (m *mockSessionRepo) FindByRefreshToken(_ context.Context, rt string) (*domain.Session, error) {
	for _, s := range m.sessions {
		if s.RefreshToken == rt {
			return s, nil
		}
	}
	return nil, nil
}
func (m *mockSessionRepo) CountByUserID(_ context.Context, _ uint) (int64, error) { return 0, nil }
func (m *mockSessionRepo) ListByUserID(_ context.Context, _ uint) ([]domain.Session, error) {
	return nil, nil
}
func (m *mockSessionRepo) UpdateLastActivity(_ context.Context, _ string) error { return nil }
func (m *mockSessionRepo) Delete(_ context.Context, _ string) error             { return nil }
func (m *mockSessionRepo) DeleteAllByUserID(_ context.Context, _ uint) error    { return nil }
func (m *mockSessionRepo) DeleteOldestByUserID(_ context.Context, _ uint) error { return nil }
func (m *mockSessionRepo) DeleteExpired(_ context.Context) error                { return nil }

type mockHistoryRepo struct{}

func (m *mockHistoryRepo) Create(_ context.Context, _ *domain.LoginHistory) error { return nil }
func (m *mockHistoryRepo) ListByUserID(_ context.Context, _ uint, _ int) ([]domain.LoginHistory, error) {
	return nil, nil
}

type mockRoleRepo struct{}

func (m *mockRoleRepo) FindByID(_ context.Context, _ uint) (*domain.Role, error)   { return nil, nil }
func (m *mockRoleRepo) FindByName(_ context.Context, _ string) (*domain.Role, error) {
	return nil, nil
}
func (m *mockRoleRepo) List(_ context.Context) ([]domain.Role, error)     { return nil, nil }
func (m *mockRoleRepo) Create(_ context.Context, _ *domain.Role) error    { return nil }
func (m *mockRoleRepo) Update(_ context.Context, _ *domain.Role) error    { return nil }
func (m *mockRoleRepo) Delete(_ context.Context, _ uint) error            { return nil }
func (m *mockRoleRepo) SetPermissions(_ context.Context, _ uint, _ []uint) error { return nil }
func (m *mockRoleRepo) GetPermissionKeys(_ context.Context, _ uint) ([]string, error) {
	return []string{"users:read", "users:create"}, nil
}

// --- Helpers ---

func newTestService() (*AuthService, *mockSessionRepo) {
	hashed, _ := bcrypt.GenerateFromPassword([]byte("password123"), bcrypt.MinCost)
	userRepo := &mockUserRepo{
		users: map[string]*domain.User{
			"test@example.com": {
				ID:       1,
				Email:    "test@example.com",
				Name:     "Test User",
				Password: string(hashed),
				RoleID:   1,
				Role:     domain.Role{Name: "admin"},
			},
		},
	}
	sessionRepo := &mockSessionRepo{}
	svc := NewAuthService(userRepo, sessionRepo, &mockHistoryRepo{}, &mockRoleRepo{}, "test-secret")
	return svc, sessionRepo
}

// --- Tests ---

func TestLogin_Success(t *testing.T) {
	svc, sessionRepo := newTestService()

	accessToken, refreshToken, user, err := svc.Login(context.Background(), LoginInput{
		Email:     "test@example.com",
		Password:  "password123",
		IPAddress: "127.0.0.1",
		UserAgent: "test",
	})

	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if accessToken == "" {
		t.Fatal("expected access token")
	}
	if refreshToken == "" {
		t.Fatal("expected refresh token")
	}
	if user.Email != "test@example.com" {
		t.Fatalf("expected test@example.com, got %s", user.Email)
	}
	if len(sessionRepo.sessions) != 1 {
		t.Fatalf("expected 1 session, got %d", len(sessionRepo.sessions))
	}
	if sessionRepo.sessions[0].RefreshToken != refreshToken {
		t.Fatal("session refresh token mismatch")
	}
}

func TestLogin_WrongPassword(t *testing.T) {
	svc, _ := newTestService()

	_, _, _, err := svc.Login(context.Background(), LoginInput{
		Email:     "test@example.com",
		Password:  "wrong",
		IPAddress: "127.0.0.1",
		UserAgent: "test",
	})

	if err == nil {
		t.Fatal("expected error")
	}
	if err != domain.ErrInvalidCredentials {
		t.Fatalf("expected ErrInvalidCredentials, got %v", err)
	}
}

func TestLogin_UserNotFound(t *testing.T) {
	svc, _ := newTestService()

	_, _, _, err := svc.Login(context.Background(), LoginInput{
		Email:     "nobody@example.com",
		Password:  "password123",
		IPAddress: "127.0.0.1",
		UserAgent: "test",
	})

	if err != domain.ErrInvalidCredentials {
		t.Fatalf("expected ErrInvalidCredentials, got %v", err)
	}
}

func TestValidateToken_Success(t *testing.T) {
	svc, _ := newTestService()

	accessToken, _, _, _ := svc.Login(context.Background(), LoginInput{
		Email:     "test@example.com",
		Password:  "password123",
		IPAddress: "127.0.0.1",
		UserAgent: "test",
	})

	claims, err := svc.ValidateToken(accessToken)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if claims.Email != "test@example.com" {
		t.Fatalf("expected test@example.com, got %s", claims.Email)
	}
	if claims.UserID != 1 {
		t.Fatalf("expected user ID 1, got %d", claims.UserID)
	}
}

func TestValidateToken_Invalid(t *testing.T) {
	svc, _ := newTestService()

	_, err := svc.ValidateToken("garbage.token.here")
	if err != domain.ErrTokenInvalid {
		t.Fatalf("expected ErrTokenInvalid, got %v", err)
	}
}

func TestRefreshSession_Success(t *testing.T) {
	svc, sessionRepo := newTestService()

	_, refreshToken, _, _ := svc.Login(context.Background(), LoginInput{
		Email:     "test@example.com",
		Password:  "password123",
		IPAddress: "127.0.0.1",
		UserAgent: "test",
	})

	newAccessToken, err := svc.RefreshSession(context.Background(), refreshToken)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if newAccessToken == "" {
		t.Fatal("expected new access token")
	}

	// Validate the new token
	claims, err := svc.ValidateToken(newAccessToken)
	if err != nil {
		t.Fatalf("new token should be valid, got %v", err)
	}
	if claims.Email != "test@example.com" {
		t.Fatalf("expected test@example.com, got %s", claims.Email)
	}
	_ = sessionRepo
}

func TestRefreshSession_ExpiredSession(t *testing.T) {
	svc, sessionRepo := newTestService()

	_, refreshToken, _, _ := svc.Login(context.Background(), LoginInput{
		Email:     "test@example.com",
		Password:  "password123",
		IPAddress: "127.0.0.1",
		UserAgent: "test",
	})

	// Expire the session
	sessionRepo.sessions[0].ExpiresAt = time.Now().Add(-1 * time.Hour)

	_, err := svc.RefreshSession(context.Background(), refreshToken)
	if err == nil {
		t.Fatal("expected error for expired session")
	}
}

func TestRefreshSession_InvalidToken(t *testing.T) {
	svc, _ := newTestService()

	_, err := svc.RefreshSession(context.Background(), "nonexistent-refresh-token")
	if err == nil {
		t.Fatal("expected error for invalid refresh token")
	}
}

func TestValidateSession_Success(t *testing.T) {
	svc, _ := newTestService()

	accessToken, _, _, _ := svc.Login(context.Background(), LoginInput{
		Email:     "test@example.com",
		Password:  "password123",
		IPAddress: "127.0.0.1",
		UserAgent: "test",
	})

	claims, _ := svc.ValidateToken(accessToken)
	err := svc.ValidateSession(context.Background(), claims, "127.0.0.1")
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
}

func TestValidateSession_IPMismatch(t *testing.T) {
	svc, _ := newTestService()

	accessToken, _, _, _ := svc.Login(context.Background(), LoginInput{
		Email:     "test@example.com",
		Password:  "password123",
		IPAddress: "127.0.0.1",
		UserAgent: "test",
	})

	claims, _ := svc.ValidateToken(accessToken)
	err := svc.ValidateSession(context.Background(), claims, "192.168.1.1")
	if err != domain.ErrSessionIPMismatch {
		t.Fatalf("expected ErrSessionIPMismatch, got %v", err)
	}
}

func TestValidateSession_IdleTimeout(t *testing.T) {
	svc, sessionRepo := newTestService()

	accessToken, _, _, _ := svc.Login(context.Background(), LoginInput{
		Email:     "test@example.com",
		Password:  "password123",
		IPAddress: "127.0.0.1",
		UserAgent: "test",
	})

	// Simulate idle for 31 minutes
	sessionRepo.sessions[0].LastActivityAt = time.Now().Add(-31 * time.Minute)

	claims, _ := svc.ValidateToken(accessToken)
	err := svc.ValidateSession(context.Background(), claims, "127.0.0.1")
	if err == nil {
		t.Fatal("expected session expired error")
	}
}

func TestLogout(t *testing.T) {
	svc, _ := newTestService()

	accessToken, _, _, _ := svc.Login(context.Background(), LoginInput{
		Email:     "test@example.com",
		Password:  "password123",
		IPAddress: "127.0.0.1",
		UserAgent: "test",
	})

	claims, _ := svc.ValidateToken(accessToken)
	err := svc.Logout(context.Background(), claims.TokenID)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
}

func TestAccessToken_ExpiresIn30Min(t *testing.T) {
	svc, _ := newTestService()

	accessToken, _, _, _ := svc.Login(context.Background(), LoginInput{
		Email:     "test@example.com",
		Password:  "password123",
		IPAddress: "127.0.0.1",
		UserAgent: "test",
	})

	claims, _ := svc.ValidateToken(accessToken)
	exp := claims.ExpiresAt.Time
	diff := time.Until(exp)

	// Should be ~30 minutes (allow 1 second tolerance)
	if diff < 29*time.Minute || diff > 31*time.Minute {
		t.Fatalf("expected ~30min expiry, got %v", diff)
	}
}

func TestJWT_ContainsPermissions(t *testing.T) {
	svc, _ := newTestService()

	accessToken, _, _, _ := svc.Login(context.Background(), LoginInput{
		Email:     "test@example.com",
		Password:  "password123",
		IPAddress: "127.0.0.1",
		UserAgent: "test",
	})

	claims, _ := svc.ValidateToken(accessToken)
	if len(claims.Permissions) != 2 {
		t.Fatalf("expected 2 permissions, got %d", len(claims.Permissions))
	}
	if claims.Permissions[0] != "users:read" {
		t.Fatalf("expected users:read, got %s", claims.Permissions[0])
	}
}
