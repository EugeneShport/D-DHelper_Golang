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

	r.GET("/swagger/gateway/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	// Публичные роуты — без авторизации
	v1Public := r.Group("/v1")
	{

		v1Public.POST("/register", h.Auth.Register)
		v1Public.POST("/login", h.Auth.Login)
		v1Public.GET("/monsters/:id", ProxyTo(cfg.SheetServiceURL))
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
		// Сцены
		api.GET("/scenes", ProxyTo(cfg.BattleServiceURL))
		api.POST("/scenes", ProxyTo(cfg.BattleServiceURL))
		api.GET("/scenes/:id", ProxyTo(cfg.BattleServiceURL))
		api.PATCH("/scenes/:id", ProxyTo(cfg.BattleServiceURL))
		api.DELETE("/scenes/:id", ProxyTo(cfg.BattleServiceURL))

		// Участники сцены
		api.GET("/scenes/:id/participants", ProxyTo(cfg.BattleServiceURL))

		// Битва
		api.POST("/scenes/:id/start", ProxyTo(cfg.BattleServiceURL))
		api.GET("/scenes/:id/battle", ProxyTo(cfg.BattleServiceURL))
		api.POST("/scenes/:id/next-turn", ProxyTo(cfg.BattleServiceURL))
		api.POST("/scenes/:id/pause", ProxyTo(cfg.BattleServiceURL))
		api.POST("/scenes/:id/complete", ProxyTo(cfg.BattleServiceURL))

		// HP участников
		api.PATCH("/participants/:id/hp", ProxyTo(cfg.BattleServiceURL))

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
