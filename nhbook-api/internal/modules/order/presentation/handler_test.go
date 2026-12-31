package presentation_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	usecase "github.com/NewHorizonIT/nhbook-api/internal/modules/order/application/usecase"
	"github.com/NewHorizonIT/nhbook-api/internal/modules/order/domain"
	"github.com/NewHorizonIT/nhbook-api/internal/modules/order/presentation"
	"github.com/NewHorizonIT/nhbook-api/internal/shared/config"
	"github.com/NewHorizonIT/nhbook-api/internal/shared/middlewares"
	"github.com/NewHorizonIT/nhbook-api/pkg/auth"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

const testSecret = "test-secret"

type fakeOrderRepo struct {
	domain.IOrderRepository
	orders map[uuid.UUID]*domain.Order
}

func (r *fakeOrderRepo) GetOrderByID(_ context.Context, id uuid.UUID) (*domain.Order, error) {
	if order, ok := r.orders[id]; ok {
		found := *order
		return &found, nil
	}
	return nil, domain.ErrOrderNotFound
}

func (r *fakeOrderRepo) UpdateOrderStatus(_ context.Context, id uuid.UUID, status domain.OrderStatus) error {
	r.orders[id].Status = status
	return nil
}

// newRouter serves the order routes with one order of the given status, which it returns.
func newRouter(status domain.OrderStatus) (*gin.Engine, *domain.Order) {
	gin.SetMode(gin.TestMode)
	order := domain.NewOrder(uuid.New())
	order.Status = status
	repo := &fakeOrderRepo{orders: map[uuid.UUID]*domain.Order{order.ID: order}}

	router := gin.New()
	presentation.RegisterOrderRoutes(router.Group("/"), presentation.NewOrderHandler(
		usecase.NewCreateOrderFromCartUsecase(repo, nil),
		usecase.NewGetOrderUsecase(repo),
		usecase.NewListOrdersUsecase(repo),
		usecase.NewCancelOrderUsecase(repo),
	), middlewares.RequireAuth(config.JWTConfig{Secret: testSecret}))
	return router, order
}

func call(t *testing.T, router http.Handler, method, orderID string, userID uuid.UUID) *httptest.ResponseRecorder {
	t.Helper()
	token, err := auth.GenerateJWT(auth.AccessToken, userID.String(), "CUSTOMER", testSecret, time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	req := httptest.NewRequest(method, strings.TrimSuffix("/orders/"+orderID, "/"), nil)
	req.Header.Set("Authorization", "Bearer "+token)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	return rec
}

func TestOwnerCanViewAndCancelOrder(t *testing.T) {
	router, order := newRouter(domain.OrderStatusPending)

	if rec := call(t, router, http.MethodGet, order.ID.String(), order.UserID); rec.Code != http.StatusOK {
		t.Errorf("get = %d, want 200: %s", rec.Code, rec.Body)
	}
	if rec := call(t, router, http.MethodDelete, order.ID.String(), order.UserID); rec.Code != http.StatusNoContent {
		t.Errorf("cancel = %d, want 204: %s", rec.Code, rec.Body)
	}
	if order.Status != domain.OrderStatusCancelled {
		t.Errorf("status = %s, want CANCELLED", order.Status)
	}
}

func TestOtherUsersOrderLooksMissing(t *testing.T) {
	router, order := newRouter(domain.OrderStatusPending)
	stranger := uuid.New()

	for _, method := range []string{http.MethodGet, http.MethodDelete} {
		others := call(t, router, method, order.ID.String(), stranger)
		missing := call(t, router, method, uuid.NewString(), stranger)
		if others.Code != http.StatusNotFound || missing.Code != http.StatusNotFound {
			t.Errorf("%s: other user's order = %d, missing order = %d, want 404 for both", method, others.Code, missing.Code)
		}
		if others.Body.String() != missing.Body.String() {
			t.Errorf("%s: responses differ: %s and %s", method, others.Body, missing.Body)
		}
	}
	if order.Status != domain.OrderStatusPending {
		t.Errorf("status = %s, want it unchanged", order.Status)
	}
}

func TestOrderErrors(t *testing.T) {
	router, order := newRouter(domain.OrderStatusShipped)

	if rec := call(t, router, http.MethodDelete, order.ID.String(), order.UserID); rec.Code != http.StatusConflict {
		t.Errorf("cancel shipped order = %d, want 409", rec.Code)
	}
	for _, method := range []string{http.MethodGet, http.MethodDelete} {
		if rec := call(t, router, method, "abc", order.UserID); rec.Code != http.StatusBadRequest {
			t.Errorf("%s malformed ID = %d, want 400", method, rec.Code)
		}
	}
}

func TestCreateOrderWithoutCartPort(t *testing.T) {
	router, order := newRouter(domain.OrderStatusPending)
	if rec := call(t, router, http.MethodPost, "", order.UserID); rec.Code != http.StatusNotImplemented {
		t.Errorf("create = %d, want 501: %s", rec.Code, rec.Body)
	}
}
