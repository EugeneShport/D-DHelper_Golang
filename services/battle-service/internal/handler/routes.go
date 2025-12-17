package handler

import (
	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
)

// SetupRoutes регистрирует все маршруты для BattleService и SceneService
func SetupRoutes(r *gin.RouterGroup, h *Handlers) {
	r.GET("/swagger/battle-service/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))
	// ---------- Monsters  ----------
	monsters := r.Group("/monsters")
	{
		monsters.GET("/", h.Monster.GetMonsters)
		monsters.GET("/search", h.Monster.SearchMonsters)
		monsters.GET("/:id", h.Monster.GetMonster)
	}

	// --- Scene Templates ---
	templates := r.Group("/templates")
	{
		templates.GET("/", h.SceneTemplate.ListMyTemplates)
		templates.GET("/available", h.SceneTemplate.ListAvailableTemplates)
		templates.GET("/:templateID", h.SceneTemplate.GetSceneTemplateByID)
		templates.POST("/", h.SceneTemplate.CreateSceneTemplate)
		templates.PATCH("/:templateID", h.SceneTemplate.UpdateSceneTemplate)
		templates.DELETE("/:templateID", h.SceneTemplate.DeleteTemplate)
		templates.POST("/:templateID/activate", h.SceneInstance.Activate)
	}

	// --- Scene Instances ---
	instances := r.Group("/instances")
	{
		instances.GET("/:instanceID", h.SceneInstance.GetInstanceByID)
		instances.PATCH("/:instanceID/actor", h.SceneInstance.UpdateActor)
		instances.PATCH("/:instanceID/initiative", h.SceneInstance.SetInitiative)
		instances.POST("/:instanceID/next-turn", h.SceneInstance.NextTurn)
		instances.POST("/:instanceID/pause", h.SceneInstance.PauseScene)
		instances.POST("/:instanceID/finish", h.SceneInstance.FinishScene)
		instances.PATCH("/:instanceID/players", h.SceneInstance.SetPlayers)
	}

	// --- Battle ---
	battle := r.Group("/battle")
	{
		battle.POST("/:instanceID/save-result", h.Battle.SaveResult)
		battle.POST("/combat-results/:resultId", h.Battle.GetResults)
	}
}
