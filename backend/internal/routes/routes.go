package routes

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"golang.org/x/time/rate"

	"semplapipak/backend/internal/config"
	"semplapipak/backend/internal/handlers"
	"semplapipak/backend/internal/middleware"
)

func Register(router *gin.Engine, cfg config.Config, authHandler *handlers.AuthHandler, opsHandler *handlers.OperationsHandler, authMiddleware gin.HandlerFunc) {
	router.Use(gin.Recovery(), middleware.SecurityHeaders(), middleware.CORS(cfg), middleware.BodyLimit(1<<20))

	router.GET("/healthz", func(c *gin.Context) {
		handlers.Respond(c, http.StatusOK, gin.H{"status": "ok"}, "Success")
	})

	v1 := router.Group("/api/v1")
	v1.POST("/auth/register", middleware.RateLimit(rate.Every(2*time.Second), 5), authHandler.Register)
	v1.POST("/auth/login", middleware.RateLimit(rate.Every(2*time.Second), 5), authHandler.Login)

	protected := v1.Group("")
	protected.Use(authMiddleware)
	protected.POST("/auth/logout", authHandler.Logout)
	protected.GET("/auth/me", authHandler.Me)
	protected.GET("/dashboard", opsHandler.Dashboard)
	protected.GET("/clients", opsHandler.ListClients)
	protected.POST("/clients", opsHandler.CreateClient)
	protected.GET("/warehouses", opsHandler.ListWarehouses)
	protected.POST("/warehouses", opsHandler.CreateWarehouse)
	protected.GET("/products", opsHandler.ListProducts)
	protected.POST("/products", opsHandler.CreateProduct)
	protected.GET("/inventory", opsHandler.ListInventory)
	protected.POST("/inventory", opsHandler.UpsertInventory)
	protected.GET("/orders", opsHandler.ListOrders)
	protected.POST("/orders/sync", opsHandler.SyncOrder)
	protected.GET("/sync-jobs", opsHandler.ListSyncJobs)
	protected.POST("/sync-jobs", opsHandler.CreateSyncJob)

	router.NoRoute(handlers.NotFound)
}
