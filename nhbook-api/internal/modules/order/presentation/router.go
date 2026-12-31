package presentation

import "github.com/gin-gonic/gin"

// RegisterOrderRoutes registers order module routes, all of which need a logged-in user
func RegisterOrderRoutes(r *gin.RouterGroup, handler *OrderHandler, requireAuth gin.HandlerFunc) {
	ordersRouter := r.Group("/orders", requireAuth)
	{
		ordersRouter.POST("", handler.CreateOrderFromCart)     // Create order from cart
		ordersRouter.GET("", handler.ListOrders)               // List user's orders
		ordersRouter.GET("/:order_id", handler.GetOrder)       // Get order details
		ordersRouter.DELETE("/:order_id", handler.CancelOrder) // Cancel order
	}
}
