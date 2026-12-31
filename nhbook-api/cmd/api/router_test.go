package main

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/NewHorizonIT/nhbook-api/docs"
	"github.com/NewHorizonIT/nhbook-api/internal/shared/config"
	"github.com/NewHorizonIT/nhbook-api/pkg/auth"
	"github.com/NewHorizonIT/nhbook-api/pkg/logger"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"go.uber.org/zap"
)

var testConfig = &config.Config{JWT: config.JWTConfig{Secret: "test-secret", AccessExpirationMinutes: 15, RefreshExpirationMinutes: 60}}

// newTestRouter returns the real router. Nothing listens on the database address:
// a request that gets past the middlewares fails in its handler.
func newTestRouter(t *testing.T) *gin.Engine {
	t.Helper()
	gin.SetMode(gin.TestMode)
	db, err := sql.Open("postgres", "postgres://127.0.0.1:1/none?sslmode=disable&connect_timeout=1")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })

	return newRouter(testConfig, &logger.Logger{App: zap.NewNop(), Request: zap.NewNop(), Error: zap.NewNop()}, db)
}

// describe returns the path without the API prefix and whether the route is meant to be public.
func describe(route gin.RouteInfo) (path string, public bool) {
	path = strings.TrimPrefix(route.Path, "/api/v1")
	switch route.Method + " " + path {
	case "POST /auth/signup", "POST /auth/login", "GET /health", "GET /swagger/*any":
		return path, true
	}
	return path, isBook(path) && route.Method == http.MethodGet
}

func isBook(path string) bool { return path == "/books" || strings.HasPrefix(path, "/books/") }

// TestRouteAccess walks every registered route, so a new one that is left open by mistake fails here.
func TestRouteAccess(t *testing.T) {
	router := newTestRouter(t)
	token := func(role string) string {
		token, err := auth.GenerateJWT(auth.AccessToken, uuid.NewString(), role, testConfig.JWT.Secret, time.Minute)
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
		path, public := describe(route)
		name := route.Method + " " + path

		if public {
			if got := call(route, ""); blocked(got) {
				t.Errorf("%s without token = %d, want it public", name, got)
			}
			continue
		}
		if got := call(route, ""); got != http.StatusUnauthorized {
			t.Errorf("%s without token = %d, want 401", name, got)
		}
		if got := call(route, customer); isBook(path) && got != http.StatusForbidden || !isBook(path) && blocked(got) {
			t.Errorf("%s as customer = %d", name, got)
		}
		if got := call(route, admin); blocked(got) {
			t.Errorf("%s as admin = %d, want it allowed", name, got)
		}
	}
}

// TestSwaggerMatchesRoutes checks that every route is documented and marked as protected when it is.
func TestSwaggerMatchesRoutes(t *testing.T) {
	var doc struct {
		Paths map[string]map[string]struct {
			Security []map[string][]string `json:"security"`
		} `json:"paths"`
	}
	if err := json.Unmarshal([]byte(docs.SwaggerInfo.ReadDoc()), &doc); err != nil {
		t.Fatal(err)
	}

	param := regexp.MustCompile(`:(\w+)`)
	for _, route := range newTestRouter(t).Routes() {
		path, public := describe(route)
		if path == "/health" || path == "/swagger/*any" {
			continue
		}
		operation, ok := doc.Paths[param.ReplaceAllString(path, "{$1}")][strings.ToLower(route.Method)]
		if !ok {
			t.Errorf("%s %s is not documented; add annotations and run make swagger-gen", route.Method, path)
		} else if locked := len(operation.Security) > 0; locked == public {
			t.Errorf("%s %s: documented as protected = %t, want %t", route.Method, path, locked, !public)
		}
	}
}
