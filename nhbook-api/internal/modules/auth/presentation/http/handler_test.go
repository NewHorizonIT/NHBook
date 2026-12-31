package presentation_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/NewHorizonIT/nhbook-api/internal/modules/auth/application/usecase"
	"github.com/NewHorizonIT/nhbook-api/internal/modules/auth/domain"
	presentation "github.com/NewHorizonIT/nhbook-api/internal/modules/auth/presentation/http"
	"github.com/NewHorizonIT/nhbook-api/internal/shared/config"
	"github.com/NewHorizonIT/nhbook-api/pkg/auth"
	"github.com/gin-gonic/gin"
)

const testSecret = "test-secret"

type fakeUserRepo struct {
	domain.IUserRepository
	users map[string]*domain.User
}

func (r *fakeUserRepo) CheckUserExists(_ context.Context, _, email string) (bool, error) {
	_, ok := r.users[email]
	return ok, nil
}

func (r *fakeUserRepo) CreateUser(_ context.Context, user *domain.User) error {
	r.users[user.Email.String()] = user
	return nil
}

func (r *fakeUserRepo) GetUserByEmail(_ context.Context, email string) (*domain.User, error) {
	if user, ok := r.users[email]; ok {
		return user, nil
	}
	return nil, domain.ErrUserNotFound
}

func newRouter() *gin.Engine {
	return newRouterWith(&fakeUserRepo{users: map[string]*domain.User{}})
}

func newRouterWith(repo *fakeUserRepo) *gin.Engine {
	gin.SetMode(gin.TestMode)
	jwtConf := config.JWTConfig{Secret: testSecret, AccessExpirationMinutes: 15, RefreshExpirationMinutes: 10080}

	router := gin.New()
	presentation.RegisterAuthRoutes(router.Group("/"), presentation.NewAuthHandler(
		usecase.NewCreateUserUsecase(repo, jwtConf),
		usecase.NewLoginUsecase(repo, jwtConf),
	))
	return router
}

type authResult struct {
	Role, Status              string
	accessToken, refreshToken string
}

func post(t *testing.T, router http.Handler, path, body string, wantStatus int) authResult {
	t.Helper()
	req := httptest.NewRequest(http.MethodPost, path, strings.NewReader(body))
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	if rec.Code != wantStatus {
		t.Fatalf("POST %s = %d, want %d: %s", path, rec.Code, wantStatus, rec.Body)
	}

	var res struct {
		Data struct {
			Role        string `json:"role"`
			Status      string `json:"status"`
			AccessToken string `json:"access_token"`
		} `json:"data"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &res); err != nil {
		t.Fatal(err)
	}
	out := authResult{Role: res.Data.Role, Status: res.Data.Status, accessToken: res.Data.AccessToken}
	for _, cookie := range rec.Result().Cookies() {
		if cookie.Name == "refresh_token" {
			out.refreshToken = cookie.Value
		}
	}
	return out
}

func assertToken(t *testing.T, name, token string, tokenType auth.TokenType, want time.Duration) *auth.Claims {
	t.Helper()
	claims, err := auth.ParseJWT(token, testSecret, tokenType)
	if err != nil {
		t.Fatalf("%s token is not valid: %v", name, err)
	}
	if diff := (time.Until(claims.ExpiresAt.Time) - want).Abs(); diff > 5*time.Second {
		t.Errorf("%s token expires in %v, want about %v", name, time.Until(claims.ExpiresAt.Time), want)
	}
	return claims
}

func TestTokensLiveForConfiguredMinutes(t *testing.T) {
	router := newRouter()
	signup := post(t, router, "/auth/signup", `{"username":"an","email":"an@example.com","password":"password1"}`, http.StatusCreated)
	login := post(t, router, "/auth/login", `{"email":"an@example.com","password":"password1"}`, http.StatusOK)

	for name, res := range map[string]authResult{"signup": signup, "login": login} {
		assertToken(t, name+" access", res.accessToken, auth.AccessToken, 15*time.Minute)
		assertToken(t, name+" refresh", res.refreshToken, auth.RefreshToken, 7*24*time.Hour)
	}
}

func TestSignUpIgnoresRoleAndStatusFromRequest(t *testing.T) {
	res := post(t, newRouter(), "/auth/signup",
		`{"username":"an","email":"an@example.com","password":"password1","role":"ADMIN","status":"INACTIVE"}`,
		http.StatusCreated)

	if res.Role != "CUSTOMER" || res.Status != "ACTIVE" {
		t.Errorf("got role=%s status=%s, want CUSTOMER/ACTIVE", res.Role, res.Status)
	}
	if claims := assertToken(t, "access", res.accessToken, auth.AccessToken, 15*time.Minute); claims.Role != "CUSTOMER" {
		t.Errorf("token role = %s, want CUSTOMER", claims.Role)
	}
}

func TestInactiveUserCannotLogin(t *testing.T) {
	repo := &fakeUserRepo{users: map[string]*domain.User{}}
	router := newRouterWith(repo)
	post(t, router, "/auth/signup", `{"username":"an","email":"an@example.com","password":"password1"}`, http.StatusCreated)
	repo.users["an@example.com"].Status = domain.StatusInactive

	res := post(t, router, "/auth/login", `{"email":"an@example.com","password":"password1"}`, http.StatusForbidden)
	if res.accessToken != "" || res.refreshToken != "" {
		t.Error("inactive user got a token")
	}
	// A wrong password must not reveal that the account exists and is inactive.
	post(t, router, "/auth/login", `{"email":"an@example.com","password":"password2"}`, http.StatusUnauthorized)
}
