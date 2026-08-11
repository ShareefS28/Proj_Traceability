package handler

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"

	"github.com/sta-traceability/backend/internal/domain"
	"github.com/sta-traceability/backend/internal/service"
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
func (m *mockUserRepo) Create(_ context.Context, u *domain.User) error       { m.users[u.Email] = u; return nil }
func (m *mockUserRepo) List(_ context.Context) ([]domain.User, error)         { return nil, nil }
func (m *mockUserRepo) Delete(_ context.Context, _ string) error              { return nil }
func (m *mockUserRepo) UpdateRole(_ context.Context, _ string, _ uint) error  { return nil }

type mockSessionRepo struct {
	sessions []*domain.Session
}

func (m *mockSessionRepo) Create(_ context.Context, s *domain.Session) error {
	m.sessions = append(m.sessions, s)
	return nil
}
func (m *mockSessionRepo) FindByTokenID(_ context.Context, id string) (*domain.Session, error) {
	for _, s := range m.sessions {
		if s.TokenID == id {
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
func (m *mockSessionRepo) CountByUserID(_ context.Context, _ uint) (int64, error)  { return 0, nil }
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

func (m *mockRoleRepo) FindByID(_ context.Context, _ uint) (*domain.Role, error)     { return nil, nil }
func (m *mockRoleRepo) FindByName(_ context.Context, _ string) (*domain.Role, error) { return nil, nil }
func (m *mockRoleRepo) List(_ context.Context) ([]domain.Role, error)                { return nil, nil }
func (m *mockRoleRepo) Create(_ context.Context, _ *domain.Role) error               { return nil }
func (m *mockRoleRepo) Update(_ context.Context, _ *domain.Role) error               { return nil }
func (m *mockRoleRepo) Delete(_ context.Context, _ uint) error                       { return nil }
func (m *mockRoleRepo) SetPermissions(_ context.Context, _ uint, _ []uint) error     { return nil }
func (m *mockRoleRepo) GetPermissionKeys(_ context.Context, _ uint) ([]string, error) {
	return []string{"*:*"}, nil
}

// --- Setup ---

func setupTestRouter() (*gin.Engine, *service.AuthService) {
	gin.SetMode(gin.TestMode)

	hashed, _ := bcrypt.GenerateFromPassword([]byte("password123"), bcrypt.MinCost)
	userRepo := &mockUserRepo{
		users: map[string]*domain.User{
			"test@example.com": {
				ID: 1, Email: "test@example.com", Name: "Test",
				Password: string(hashed), RoleID: 1,
				Role: domain.Role{Name: "admin", Permissions: []domain.Permission{{Module: "*", Action: "*"}}},
			},
		},
	}
	sessionRepo := &mockSessionRepo{}
	authService := service.NewAuthService(userRepo, sessionRepo, &mockHistoryRepo{}, &mockRoleRepo{}, "test-secret")

	handler := NewAuthHandler(authService, false)

	r := gin.New()
	r.POST("/auth/login", handler.Login)
	r.POST("/auth/refresh", handler.Refresh)

	api := r.Group("/api")
	api.Use(AuthMiddleware(authService))
	api.GET("/me", handler.Me)
	api.POST("/logout", handler.Logout)

	return r, authService
}

func loginAndGetCookies(t *testing.T, r *gin.Engine) []*http.Cookie {
	t.Helper()
	body, _ := json.Marshal(map[string]string{"email": "test@example.com", "password": "password123"})
	req := httptest.NewRequest("POST", "/auth/login", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("login failed: %d — %s", w.Code, w.Body.String())
	}
	return w.Result().Cookies()
}

func findCookie(cookies []*http.Cookie, name string) *http.Cookie {
	for _, c := range cookies {
		if c.Name == name {
			return c
		}
	}
	return nil
}

// --- Tests ---

func TestLoginHandler_SetsCookies(t *testing.T) {
	r, _ := setupTestRouter()
	cookies := loginAndGetCookies(t, r)

	access := findCookie(cookies, "access_token")
	refresh := findCookie(cookies, "refresh_token")

	if access == nil {
		t.Fatal("expected access_token cookie")
	}
	if refresh == nil {
		t.Fatal("expected refresh_token cookie")
	}
	if !access.HttpOnly {
		t.Fatal("access_token should be httpOnly")
	}
	if !refresh.HttpOnly {
		t.Fatal("refresh_token should be httpOnly")
	}
	if refresh.Path != "/auth/refresh" {
		t.Fatalf("refresh_token path should be /auth/refresh, got %s", refresh.Path)
	}
}

func TestLoginHandler_ReturnsUser(t *testing.T) {
	r, _ := setupTestRouter()
	body, _ := json.Marshal(map[string]string{"email": "test@example.com", "password": "password123"})
	req := httptest.NewRequest("POST", "/auth/login", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	var resp map[string]map[string]interface{}
	json.Unmarshal(w.Body.Bytes(), &resp)

	user := resp["data"]["user"].(map[string]interface{})
	if user["email"] != "test@example.com" {
		t.Fatalf("expected email in response, got %v", user)
	}
}

func TestLoginHandler_WrongPassword_Returns401(t *testing.T) {
	r, _ := setupTestRouter()
	body, _ := json.Marshal(map[string]string{"email": "test@example.com", "password": "wrong"})
	req := httptest.NewRequest("POST", "/auth/login", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401, got %d", w.Code)
	}

	var resp map[string]map[string]string
	json.Unmarshal(w.Body.Bytes(), &resp)
	if resp["error"]["code"] != "401001001" {
		t.Fatalf("expected error code 401001001, got %s", resp["error"]["code"])
	}
}

func TestLoginHandler_InvalidBody_Returns400(t *testing.T) {
	r, _ := setupTestRouter()
	req := httptest.NewRequest("POST", "/auth/login", bytes.NewReader([]byte("not json")))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", w.Code)
	}
}

func TestMe_WithValidCookie_Returns200(t *testing.T) {
	r, _ := setupTestRouter()
	cookies := loginAndGetCookies(t, r)

	req := httptest.NewRequest("GET", "/api/me", nil)
	for _, c := range cookies {
		req.AddCookie(c)
	}
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d — %s", w.Code, w.Body.String())
	}
}

func TestMe_NoCookie_Returns401(t *testing.T) {
	r, _ := setupTestRouter()
	req := httptest.NewRequest("GET", "/api/me", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401, got %d", w.Code)
	}
}

func TestRefresh_WithValidCookie_ReturnsNewAccessToken(t *testing.T) {
	r, _ := setupTestRouter()
	cookies := loginAndGetCookies(t, r)

	refreshCookie := findCookie(cookies, "refresh_token")
	req := httptest.NewRequest("POST", "/auth/refresh", nil)
	req.AddCookie(refreshCookie)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d — %s", w.Code, w.Body.String())
	}

	newAccess := findCookie(w.Result().Cookies(), "access_token")
	if newAccess == nil {
		t.Fatal("expected new access_token cookie after refresh")
	}
}

func TestRefresh_NoCookie_Returns401(t *testing.T) {
	r, _ := setupTestRouter()
	req := httptest.NewRequest("POST", "/auth/refresh", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401, got %d", w.Code)
	}
}

func TestLogout_ClearsCookies(t *testing.T) {
	r, _ := setupTestRouter()
	cookies := loginAndGetCookies(t, r)

	req := httptest.NewRequest("POST", "/api/logout", nil)
	for _, c := range cookies {
		req.AddCookie(c)
	}
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", w.Code)
	}

	// Check cookies are cleared (MaxAge < 0)
	for _, c := range w.Result().Cookies() {
		if c.Name == "access_token" || c.Name == "refresh_token" {
			if c.MaxAge >= 0 {
				t.Fatalf("expected cookie %s to be cleared (MaxAge<0), got %d", c.Name, c.MaxAge)
			}
		}
	}
}

func TestAccessTokenCookie_Expires30Min(t *testing.T) {
	r, _ := setupTestRouter()
	cookies := loginAndGetCookies(t, r)

	access := findCookie(cookies, "access_token")
	expected := int(domain.AccessTokenExpiry.Seconds())
	if access.MaxAge != expected {
		t.Fatalf("expected MaxAge=%d, got %d", expected, access.MaxAge)
	}
}

func TestRefreshTokenCookie_Expires7Days(t *testing.T) {
	r, _ := setupTestRouter()
	cookies := loginAndGetCookies(t, r)

	refresh := findCookie(cookies, "refresh_token")
	expected := int(domain.RefreshTokenExpiry.Seconds())
	if refresh.MaxAge != expected {
		t.Fatalf("expected MaxAge=%d, got %d", expected, refresh.MaxAge)
	}
}

// Suppress unused import
var _ = time.Now
