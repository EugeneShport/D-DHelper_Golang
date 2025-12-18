package handler

import (
	"api-gateway/internal/config"
	"api-gateway/internal/middleware"
	"api-gateway/internal/service"

	"github.com/gin-gonic/gin"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
)

// SetupRoutes — единственное место, где описана вся карта API
func SetupRoutes(r *gin.Engine, h *Handlers, cfg *config.Config, authService *service.AuthService) {
	// Глобальные middleware
	r.Use(gin.Recovery())
	r.Use(middleware.GinLogger())
	r.Use(middleware.GinPrometheus())
	r.Use(middleware.CORS())

	// Health & metrics
	r.GET("/health", h.Root.Health)
	r.GET("/status", h.Root.Status)
	r.GET("/metrics", gin.WrapH(promhttp.Handler()))

	// Публичные роуты — без авторизации
	v1Public := r.Group("/v1")
	{
		v1Public.POST("/register", h.Auth.Register)
		v1Public.POST("/login", h.Auth.Login)
		v1Public.GET("/monsters/:id", ProxyTo(cfg.SheetServiceURL))
	}

	docs := v1Public.Group("/swagger")
	{
		docs.Any("/gateway/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))
		docs.Any("/sheet-service/*any", ProxyTo(cfg.SheetServiceURL))
		docs.Any("/battle-service/*any", ProxyTo(cfg.BattleServiceURL))
	}

	// Защищённые роуты — только с валидной сессией
	api := r.Group("/v1")
	api.Use(middleware.GinAuth(authService))
	{
		// === Аутентификация ===
		api.POST("/logout", h.Auth.Logout)
		api.GET("/profile", h.Auth.Profile)
		api.GET("/auth/validate", h.Auth.ValidateSession)

		// === Прокси в Sheet Service (монстры) ===
		monsters := api.Group("/monsters")
		{
			monsters.GET("", ProxyTo(cfg.SheetServiceURL)) // GET    /v1/monsters
			//monsters.GET("/:id", ProxyTo(cfg.SheetServiceURL))    // GET    /v1/monsters/:id
			monsters.POST("", ProxyTo(cfg.SheetServiceURL))       // POST   /v1/monsters
			monsters.PATCH("/:id", ProxyTo(cfg.SheetServiceURL))  // PATCH  /v1/monsters/:id
			monsters.DELETE("/:id", ProxyTo(cfg.SheetServiceURL)) // DELETE /v1/monsters/:id
		}

		// === Прокси в Battle Service ===
		templates := api.Group("/templates")
		{
			templates.GET("", ProxyTo(cfg.BattleServiceURL))                       // GET    /v1/templates
			templates.GET("/", ProxyTo(cfg.BattleServiceURL))                      // GET    /v1/templates/
			templates.GET("/available", ProxyTo(cfg.BattleServiceURL))             // GET    /v1/templates/available
			templates.GET("/:templateID", ProxyTo(cfg.BattleServiceURL))           // GET    /v1/templates/:templateID
			templates.POST("", ProxyTo(cfg.BattleServiceURL))                      // POST   /v1/templates
			templates.POST("/", ProxyTo(cfg.BattleServiceURL))                     // POST   /v1/templates/
			templates.PATCH("/:templateID", ProxyTo(cfg.BattleServiceURL))         // PATCH  /v1/templates/:templateID
			templates.DELETE("/:templateID", ProxyTo(cfg.BattleServiceURL))        // DELETE /v1/templates/:templateID
			templates.POST("/:templateID/activate", ProxyTo(cfg.BattleServiceURL)) // POST /v1/templates/:templateID/activate
		}

		// ---- Scene Instances ----
		instances := api.Group("/instances")
		{
			instances.GET("/:instanceID", ProxyTo(cfg.BattleServiceURL))              // GET    /v1/instances/:instanceID
			instances.PATCH("/:instanceID/actor", ProxyTo(cfg.BattleServiceURL))      // PATCH  /v1/instances/:instanceID/actor
			instances.PATCH("/:instanceID/initiative", ProxyTo(cfg.BattleServiceURL)) // PATCH /v1/instances/:instanceID/initiative
			instances.POST("/:instanceID/next-turn", ProxyTo(cfg.BattleServiceURL))   // POST   /v1/instances/:instanceID/next-turn
			instances.POST("/:instanceID/pause", ProxyTo(cfg.BattleServiceURL))       // POST   /v1/instances/:instanceID/pause
			instances.POST("/:instanceID/finish", ProxyTo(cfg.BattleServiceURL))      // POST   /v1/instances/:instanceID/finish
			instances.PATCH("/:instanceID/players", ProxyTo(cfg.BattleServiceURL))    // PATCH /v1/instances/:instanceID/players
		}

		// ---- Battle ----
		battle := api.Group("/battle")
		{
			battle.POST("/:instanceID/save-result", ProxyTo(cfg.BattleServiceURL))  // POST /v1/battle/:instanceID/save-result
			battle.POST("/combat-results/:resultId", ProxyTo(cfg.BattleServiceURL)) // POST /v1/battle/combat-results/:resultId
		}
	}

	// === Админка (в будущем) ===
	// admin := api.Group("/users")
	// admin.Use(middleware.AdminOnly())
	// {
	// 	admin.POST("", h.User.CreateUser)
	// 	admin.GET("",  h.User.GetUsers)
	// 	admin.PUT("",  h.User.UpdateUser)
	// 	admin.DELETE("", h.User.DeleteUser)
	// }
}
