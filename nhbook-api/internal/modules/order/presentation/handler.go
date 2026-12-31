package presentation

import (
	"errors"
	"net/http"

	_ "github.com/NewHorizonIT/nhbook-api/internal/modules/order/application"
	usecase "github.com/NewHorizonIT/nhbook-api/internal/modules/order/application/usecase"
	"github.com/NewHorizonIT/nhbook-api/internal/modules/order/domain"
	"github.com/NewHorizonIT/nhbook-api/internal/shared/middlewares"
	"github.com/NewHorizonIT/nhbook-api/pkg/errs"
	"github.com/gin-gonic/gin"
	validatorpkg "github.com/go-playground/validator/v10"
	"github.com/google/uuid"
)

var errInvalidOrderID = errs.NewDomainError(errs.CodeInvalidInput, "Invalid order ID format", http.StatusBadRequest)

type OrderHandler struct {
	createOrderUsecase *usecase.CreateOrderFromCartUsecase
	getOrderUsecase    *usecase.GetOrderUsecase
	listOrdersUsecase  *usecase.ListOrdersUsecase
	cancelOrderUsecase *usecase.CancelOrderUsecase
	validator          *validatorpkg.Validate
}

func NewOrderHandler(
	createOrderUsecase *usecase.CreateOrderFromCartUsecase,
	getOrderUsecase *usecase.GetOrderUsecase,
	listOrdersUsecase *usecase.ListOrdersUsecase,
	cancelOrderUsecase *usecase.CancelOrderUsecase,
) *OrderHandler {
	return &OrderHandler{
		createOrderUsecase: createOrderUsecase,
		getOrderUsecase:    getOrderUsecase,
		listOrdersUsecase:  listOrdersUsecase,
		cancelOrderUsecase: cancelOrderUsecase,
		validator:          validatorpkg.New(),
	}
}

// CreateOrderFromCart godoc
// @Summary      Create order from cart
// @Description  Create a new order from user's shopping cart
// @Tags         orders
// @Accept       json
// @Produce      json
// @Success      201 {object} application.CreateOrderResponseDTO
// @Failure      401 "Missing or invalid access token"
// @Failure      501 "Not available yet"
// @Router       /orders [post]
// @Security     BearerAuth
func (h *OrderHandler) CreateOrderFromCart(c *gin.Context) {
	userID := middlewares.UserID(c)

	ctx := c.Request.Context()
	result, err := h.createOrderUsecase.Execute(ctx, userID)
	if err != nil {
		h.handleError(c, err)
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"success": true,
		"data":    result,
	})
}

// GetOrder godoc
// @Summary      Get order details
// @Description  Retrieve order details by order ID
// @Tags         orders
// @Accept       json
// @Produce      json
// @Param        order_id path string true "Order ID"
// @Success      200 {object} application.OrderDTO
// @Failure      400 "Invalid order ID"
// @Failure      401 "Missing or invalid access token"
// @Failure      404 "Order not found, or it belongs to another user"
// @Router       /orders/{order_id} [get]
// @Security     BearerAuth
func (h *OrderHandler) GetOrder(c *gin.Context) {
	orderID, err := uuid.Parse(c.Param("order_id"))
	if err != nil {
		h.handleError(c, errInvalidOrderID)
		return
	}

	ctx := c.Request.Context()
	result, err := h.getOrderUsecase.Execute(ctx, middlewares.UserID(c), orderID)
	if err != nil {
		h.handleError(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data":    result,
	})
}

// ListOrders godoc
// @Summary      List user's orders
// @Description  Retrieve paginated list of user's orders
// @Tags         orders
// @Accept       json
// @Produce      json
// @Param        page query int false "Page number" default(1)
// @Param        limit query int false "Items per page" default(10)
// @Success      200 {object} application.ListOrdersDTO
// @Failure      401 "Missing or invalid access token"
// @Router       /orders [get]
// @Security     BearerAuth
func (h *OrderHandler) ListOrders(c *gin.Context) {
	userID := middlewares.UserID(c)

	// Get pagination params
	page := 1
	limit := 10
	c.BindQuery(&struct {
		Page  *int `form:"page" binding:"omitempty,min=1"`
		Limit *int `form:"limit" binding:"omitempty,min=1,max=100"`
	}{&page, &limit})

	ctx := c.Request.Context()
	result, err := h.listOrdersUsecase.Execute(ctx, userID, page, limit)
	if err != nil {
		h.handleError(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data":    result,
	})
}

// CancelOrder godoc
// @Summary      Cancel order
// @Description  Cancel a pending or paid order
// @Tags         orders
// @Accept       json
// @Produce      json
// @Param        order_id path string true "Order ID"
// @Success      204
// @Failure      400 "Invalid order ID"
// @Failure      401 "Missing or invalid access token"
// @Failure      404 "Order not found, or it belongs to another user"
// @Failure      409 "Order is already shipped"
// @Router       /orders/{order_id} [delete]
// @Security     BearerAuth
func (h *OrderHandler) CancelOrder(c *gin.Context) {
	orderID, err := uuid.Parse(c.Param("order_id"))
	if err != nil {
		h.handleError(c, errInvalidOrderID)
		return
	}

	ctx := c.Request.Context()
	err = h.cancelOrderUsecase.Execute(ctx, middlewares.UserID(c), orderID)
	if err != nil {
		h.handleError(c, err)
		return
	}

	c.JSON(http.StatusNoContent, nil)
}

// handleError maps the module's domain errors to HTTP responses.
func (h *OrderHandler) handleError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, domain.ErrOrderNotFound):
		err = errs.NewDomainError(errs.CodeNotFound, "Order not found", http.StatusNotFound)
	case errors.Is(err, domain.ErrCannotCancelShipped):
		err = errs.NewDomainError(errs.CodeConflict, err.Error(), http.StatusConflict)
	case errors.Is(err, domain.ErrOrderEmpty):
		err = errs.NewDomainError(errs.CodeInvalidInput, err.Error(), http.StatusBadRequest)
	}
	middlewares.HandleError(c, err)
}
