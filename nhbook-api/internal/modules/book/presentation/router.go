package presentation

import (
	"github.com/NewHorizonIT/nhbook-api/internal/shared/middlewares"
	"github.com/gin-gonic/gin"
)

// RegisterBookRoutes đăng ký các routes cho book module: đọc thì công khai, ghi thì chỉ ADMIN
func RegisterBookRoutes(r *gin.RouterGroup, handler *BookHandler, requireAuth gin.HandlerFunc) {
	public := r.Group("/books")
	{
		public.GET("", handler.GetBooks)           // Get all books with filtering
		public.GET("/search", handler.SearchBooks) // Search books
		public.GET("/:id", handler.GetBook)        // Get book by ID

		public.GET("/authors/:id", handler.GetAuthor) // Get author by ID

		public.GET("/categories", handler.GetCategories)   // Get all categories
		public.GET("/categories/:id", handler.GetCategory) // Get category by ID

		public.GET("/publishers", handler.GetPublishers)    // Get all publishers
		public.GET("/publishers/:id", handler.GetPublisher) // Get publisher by ID
	}

	admin := r.Group("/books", requireAuth, middlewares.RequireRole(middlewares.RoleAdmin))
	{
		admin.POST("", handler.CreateBook)                      // Create book
		admin.PUT("/:id", handler.UpdateBook)                   // Update book
		admin.DELETE("/:id", handler.DeleteBook)                // Delete book
		admin.PATCH("/:id/adjust-stock", handler.AdjustStock)   // Adjust stock
		admin.PATCH("/:id/change-price", handler.ChangePrice)   // Change price
		admin.PATCH("/:id/toggle-active", handler.ToggleActive) // Toggle active status

		admin.POST("/authors", handler.CreateAuthor)       // Create author
		admin.PUT("/authors/:id", handler.UpdateAuthor)    // Update author
		admin.DELETE("/authors/:id", handler.DeleteAuthor) // Delete author

		admin.POST("/categories", handler.CreateCategory)       // Create category
		admin.PUT("/categories/:id", handler.UpdateCategory)    // Update category
		admin.DELETE("/categories/:id", handler.DeleteCategory) // Delete category

		admin.POST("/publishers", handler.CreatePublisher)       // Create publisher
		admin.PUT("/publishers/:id", handler.UpdatePublisher)    // Update publisher
		admin.DELETE("/publishers/:id", handler.DeletePublisher) // Delete publisher
	}
}
