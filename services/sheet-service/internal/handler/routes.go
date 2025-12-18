package handler

import (
	"sheet-service/internal/middleware"

	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"

	"github.com/gin-gonic/gin"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/collectors"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

// SetupRoutes — вся карта API в одном месте
func SetupRoutes(r *gin.Engine, h *Handler) {
	// Глобальные middleware
	r.Use(gin.Recovery())
	r.Use(middleware.GinLogger())
	r.Use(middleware.GinPrometheus())
	r.Use(middleware.UserIDFromHeader())

	// Prometheus метрики
	reg := prometheus.NewRegistry()
	reg.MustRegister(
		collectors.NewGoCollector(),
		collectors.NewProcessCollector(collectors.ProcessCollectorOpts{}),
	)

	r.GET("/metrics", gin.WrapH(promhttp.HandlerFor(reg, promhttp.HandlerOpts{
		EnableOpenMetrics: true,
	})))
	r.GET("/health", h.Health)
	r.GET("/swagger/sheet/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))
	// === API v1 ===
	v1 := r.Group("/v1")
	{
		v1.GET("/swagger/sheet-service/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

		monsters := v1.Group("/monsters")
		{
			monsters.GET("", h.GetAllMonsters)       // GET    /v1/monsters
			monsters.POST("", h.CreateMonster)       // POST   /v1/monsters
			monsters.GET("/:id", h.GetMonster)       // GET    /v1/monsters/:id
			monsters.PATCH("/:id", h.UpdateMonster)  // PATCH  /v1/monsters/:id
			monsters.DELETE("/:id", h.DeleteMonster) // DELETE /v1/monsters/:id
		}
	}
}
