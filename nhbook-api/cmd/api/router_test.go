package main

import (
	"database/sql"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/NewHorizonIT/nhbook-api/internal/shared/config"
	"github.com/NewHorizonIT/nhbook-api/pkg/auth"
	"github.com/NewHorizonIT/nhbook-api/pkg/logger"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"go.uber.org/zap"
)

// TestRouteAccess walks every registered route, so a new one that is left open by mistake fails here.
// Nothing listens on the database address: a request that gets past the middlewares fails in its handler.
func TestRouteAccess(t *testing.T) {
	gin.SetMode(gin.TestMode)
	db, err := sql.Open("postgres", "postgres://127.0.0.1:1/none?sslmode=disable&connect_timeout=1")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = db.Close() }()

	cnf := &config.Config{JWT: config.JWTConfig{Secret: "test-secret", AccessExpirationMinutes: 15, RefreshExpirationMinutes: 60}}
	router := newRouter(cnf, &logger.Logger{App: zap.NewNop(), Request: zap.NewNop(), Error: zap.NewNop()}, db)

	token := func(role string) string {
		token, err := auth.GenerateJWT(auth.AccessToken, uuid.NewString(), role, cnf.JWT.Secret, time.Minute)
		if err != nil {
			t.Fatal(err)
		}
		return token
	}
	customer, admin := token("CUSTOMER"), token("ADMIN")

	call := func(route gin.RouteInfo, token string) int {
		req := httptest.NewRequest(route.Method, strings.NewReplacer(":", "", "*", "").Replace(route.Path), nil)
		if token != "" {
			req.Header.Set("Authorization", "Bearer "+token)
		}
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)
		return rec.Code
	}
	blocked := func(status int) bool { return status == http.StatusUnauthorized || status == http.StatusForbidden }

	for _, route := range router.Routes() {
		path := strings.TrimPrefix(route.Path, "/api/v1")
		name := route.Method + " " + path
		isBook := path == "/books" || strings.HasPrefix(path, "/books/")

		switch {
		case name == "POST /auth/signup", name == "POST /auth/login", name == "GET /health",
			strings.HasPrefix(path, "/swagger/"), isBook && route.Method == http.MethodGet:
			if got := call(route, ""); blocked(got) {
				t.Errorf("%s without token = %d, want it public", name, got)
			}
		default:
			if got := call(route, ""); got != http.StatusUnauthorized {
				t.Errorf("%s without token = %d, want 401", name, got)
			}
			if got := call(route, customer); isBook && got != http.StatusForbidden || !isBook && blocked(got) {
				t.Errorf("%s as customer = %d", name, got)
			}
			if got := call(route, admin); blocked(got) {
				t.Errorf("%s as admin = %d, want it allowed", name, got)
			}
		}
	}
}
