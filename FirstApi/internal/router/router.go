package router

import (
	"example/FirstApi/internal/handler"
	"github.com/gin-gonic/gin"
)

func SetupRouter() *gin.Engine {
	router := gin.Default()

	router.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"message": "API running..."})
	})

	// BOOKS ROUTES
	books := router.Group("/api/v1/books")
	{
		books.GET("/", handler.GetBooks)
		books.POST("/", handler.AddBook)
		books.GET("/:id", handler.GetBookById)
		books.GET("/checkout", handler.CheckoutBook)
		books.GET("/returnBook", handler.ReturnBook)
		// books.PUT("/", handler.UpdateBook)
		// books.DELETE("/", handler.DeleteBook)
	}

	// USERS ROUTES
	users := router.Group("/api/v1/users")
	{
		users.GET("/", handler.GetSamsUsers)
	}

	return router
}
