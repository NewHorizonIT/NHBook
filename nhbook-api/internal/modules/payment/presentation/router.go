package presentation

import "github.com/gin-gonic/gin"

// RegisterPaymentRoutes registers payment module routes, all of which need a logged-in user
func RegisterPaymentRoutes(r *gin.RouterGroup, handler *PaymentHandler, requireAuth gin.HandlerFunc) {
	paymentsRouter := r.Group("/payments", requireAuth)
	{
		paymentsRouter.POST("", handler.CreatePayment)               // Create payment
		paymentsRouter.POST("/process", handler.ProcessPayment)      // Process payment
		paymentsRouter.GET("/:payment_id", handler.GetPaymentStatus) // Get payment status
	}
}
