package presentation_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/NewHorizonIT/nhbook-api/internal/modules/cart/application"
	"github.com/NewHorizonIT/nhbook-api/internal/modules/cart/application/usecase"
	"github.com/NewHorizonIT/nhbook-api/internal/modules/cart/domain"
	"github.com/NewHorizonIT/nhbook-api/internal/modules/cart/presentation"
	"github.com/NewHorizonIT/nhbook-api/internal/shared/config"
	"github.com/NewHorizonIT/nhbook-api/internal/shared/middlewares"
	"github.com/NewHorizonIT/nhbook-api/pkg/auth"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

const testSecret = "test-secret"

// fakeCartRepo holds at most one cart. Methods that are not defined here must not be called.
type fakeCartRepo struct {
	domain.ICartRepository
	cart *domain.Cart
}

func (r *fakeCartRepo) GetCart(context.Context, uuid.UUID) (*domain.Cart, error) {
	if r.cart == nil {
		return nil, domain.ErrCartNotFound
	}
	return r.cart, nil
}

func (r *fakeCartRepo) UpdateItemQuantity(context.Context, uuid.UUID, uuid.UUID, int) error {
	return nil
}

func call(t *testing.T, repo *fakeCartRepo, userID uuid.UUID, method, path, body string) *httptest.ResponseRecorder {
	t.Helper()
	gin.SetMode(gin.TestMode)
	router := gin.New()
	presentation.RegisterCartRoutes(router.Group("/"), presentation.NewCartHandler(
		usecase.NewGetCartUsecase(repo),
		usecase.NewAddToCartUsecase(repo),
		usecase.NewRemoveFromCartUsecase(repo),
		usecase.NewUpdateCartItemUsecase(repo),
		usecase.NewClearCartUsecase(repo),
	), middlewares.RequireAuth(config.JWTConfig{Secret: testSecret}))

	token, err := auth.GenerateJWT(auth.AccessToken, userID.String(), "CUSTOMER", testSecret, time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	req.Header.Set("Authorization", "Bearer "+token)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	return rec
}

func TestGetCartBeforeFirstItem(t *testing.T) {
	userID := uuid.New()
	rec := call(t, &fakeCartRepo{}, userID, http.MethodGet, "/cart", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200: %s", rec.Code, rec.Body)
	}

	var res struct {
		Data application.CartDTO `json:"data"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &res); err != nil {
		t.Fatal(err)
	}
	// Items must be [] rather than null, so clients can loop over it.
	if res.Data.Items == nil || len(res.Data.Items) != 0 || res.Data.UserID != userID.String() {
		t.Errorf("got %+v, want an empty cart of user %s", res.Data, userID)
	}
}

func TestCartErrors(t *testing.T) {
	body := `{"book_id":"` + uuid.NewString() + `","quantity":2}`
	item := "/cart/items/" + uuid.NewString()

	tests := []struct {
		name, method, path, body string
		cart                     *domain.Cart
		want                     int
	}{
		{"clear without cart", http.MethodDelete, "/cart", "", nil, http.StatusNoContent},
		{"remove without cart", http.MethodDelete, item, "", nil, http.StatusNoContent},
		{"update without cart", http.MethodPut, "/cart/items", body, nil, http.StatusNotFound},
		{"update item not in cart", http.MethodPut, "/cart/items", body, domain.NewCart(uuid.New()), http.StatusNotFound},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if rec := call(t, &fakeCartRepo{cart: tt.cart}, uuid.New(), tt.method, tt.path, tt.body); rec.Code != tt.want {
				t.Errorf("status = %d, want %d: %s", rec.Code, tt.want, rec.Body)
			}
		})
	}
}
