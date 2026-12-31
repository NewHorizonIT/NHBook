package middlewares_test

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/NewHorizonIT/nhbook-api/internal/shared/config"
	"github.com/NewHorizonIT/nhbook-api/internal/shared/middlewares"
	"github.com/NewHorizonIT/nhbook-api/pkg/auth"
	"github.com/gin-gonic/gin"
)

const (
	secret = "test-secret"
	userID = "0b0e7c1e-5a44-4c52-9a35-6f1f6f2f8a11"
)

func token(t *testing.T, tokenType auth.TokenType, subject, role string, ttl time.Duration) string {
	t.Helper()
	token, err := auth.GenerateJWT(tokenType, subject, role, secret, ttl)
	if err != nil {
		t.Fatal(err)
	}
	return token
}

// get calls a route behind the given middlewares that answers with the user ID.
func get(authorization string, handlers ...gin.HandlerFunc) *httptest.ResponseRecorder {
	gin.SetMode(gin.TestMode)
	router := gin.New()
	router.GET("/", append(handlers, func(c *gin.Context) { c.String(http.StatusOK, middlewares.UserID(c)) })...)

	req := httptest.NewRequest(http.MethodGet, "/", nil)
	if authorization != "" {
		req.Header.Set("Authorization", authorization)
	}
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	return rec
}

func TestRequireAuth(t *testing.T) {
	access := token(t, auth.AccessToken, userID, "CUSTOMER", time.Minute)
	tests := []struct {
		name, authorization string
		want                int
	}{
		{"access token", "Bearer " + access, http.StatusOK},
		{"lower case scheme", "bearer " + access, http.StatusOK},
		{"no header", "", http.StatusUnauthorized},
		{"no scheme", access, http.StatusUnauthorized},
		{"other scheme", "Basic " + access, http.StatusUnauthorized},
		{"seven characters before the token", "Bearer:" + access, http.StatusUnauthorized},
		{"no token", "Bearer ", http.StatusUnauthorized},
		{"refresh token", "Bearer " + token(t, auth.RefreshToken, userID, "CUSTOMER", time.Minute), http.StatusUnauthorized},
		{"expired token", "Bearer " + token(t, auth.AccessToken, userID, "CUSTOMER", -time.Minute), http.StatusUnauthorized},
		{"subject is not a UUID", "Bearer " + token(t, auth.AccessToken, "an", "CUSTOMER", time.Minute), http.StatusUnauthorized},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rec := get(tt.authorization, middlewares.RequireAuth(config.JWTConfig{Secret: secret}))
			if rec.Code != tt.want {
				t.Fatalf("status = %d, want %d: %s", rec.Code, tt.want, rec.Body)
			}
			if tt.want == http.StatusOK && rec.Body.String() != userID {
				t.Errorf("user ID = %q, want %q", rec.Body, userID)
			}
		})
	}
}

func TestRequireRole(t *testing.T) {
	requireAuth := middlewares.RequireAuth(config.JWTConfig{Secret: secret})
	requireAdmin := middlewares.RequireRole(middlewares.RoleAdmin)

	for role, want := range map[string]int{"ADMIN": http.StatusOK, "CUSTOMER": http.StatusForbidden, "": http.StatusForbidden} {
		if rec := get("Bearer "+token(t, auth.AccessToken, userID, role, time.Minute), requireAuth, requireAdmin); rec.Code != want {
			t.Errorf("role %q = %d, want %d", role, rec.Code, want)
		}
	}
	if rec := get("", requireAdmin); rec.Code != http.StatusForbidden {
		t.Errorf("without RequireAuth = %d, want 403", rec.Code)
	}
}
