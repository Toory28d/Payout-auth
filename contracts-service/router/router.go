package router

import (
	"net/http"

	"contracts-service/config"
	"contracts-service/handlers"
	"contracts-service/middleware"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
	"github.com/gin-contrib/cors"
	"time"
)

func Setup(db *gorm.DB, cfg *config.Config) *gin.Engine {
	r := gin.Default()
	r.Use(cors.New(cors.Config{
		AllowOrigins:     []string{"http://localhost:5173"},
		AllowMethods:     []string{"GET", "POST", "PATCH", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Authorization"},
		AllowCredentials: true,
		MaxAge:           12 * time.Hour,
	}))
	// Health check
	r.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok", "service": "contracts"})
	})

	tplHandler := &handlers.TemplateHandler{DB: db}
	contractHandler := &handlers.ContractHandler{DB: db}

	authMW := middleware.Auth(cfg.AuthServiceURL)
	adminMW := middleware.AdminOnly()

	api := r.Group("/api/contracts", authMW)
	{
		// ── Templates ─────────────────────────────────────────────
		// Только admin может создавать / смотреть шаблоны
		tpl := api.Group("/templates", adminMW)
		{
			tpl.POST("/", tplHandler.Create)
			tpl.GET("/", tplHandler.List)
			tpl.GET("/:id/", tplHandler.GetByID)
		}

		// ── Contracts ─────────────────────────────────────────────
		api.POST("/", adminMW, contractHandler.Create)             // создание — admin
		api.GET("/", contractHandler.List)                         // список — admin или contractor
		api.GET("/:id/", contractHandler.GetByID)                  // деталь — admin или contractor
		api.PATCH("/:id/sign/", contractHandler.Sign)              // подписание — contractor
		api.PATCH("/:id/status/", adminMW, contractHandler.UpdateStatus) // смена статуса — admin
	}

	return r
}
