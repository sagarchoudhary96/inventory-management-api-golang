package router

import (
	"net/http"

	"inventory_management/internal/handlers"
	"inventory_management/internal/middleware"

	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
	"gorm.io/gorm"
)

// SetupRouter configures Gin middleware, healthcheck, Swagger UI, and inventory routes.
func SetupRouter(db *gorm.DB, rateLimiter *middleware.RateLimiter) *gin.Engine {
	r := gin.Default()

	if rateLimiter != nil {
		r.Use(rateLimiter.Middleware())
	}

	r.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})

	r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	inventoryHandler := handlers.NewInventoryHandler(db)
	r.GET("/inventory", inventoryHandler.GetAllItems)
	r.GET("/inventory/:id", inventoryHandler.GetItemByID)
	r.POST("/inventory", inventoryHandler.CreateItem)
	r.PUT("/inventory/:id", inventoryHandler.UpdateItem)
	r.PATCH("/inventory/:id", inventoryHandler.UpdateItem)
	r.DELETE("/inventory/:id", inventoryHandler.DeleteItem)

	return r
}
