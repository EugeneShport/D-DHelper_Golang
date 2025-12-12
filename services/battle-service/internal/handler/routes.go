package handler

import "github.com/gin-gonic/gin"

// SetupRoutes регистрирует все маршруты для BattleService и SceneService
func SetupRoutes(r *gin.RouterGroup, h *Handlers) {
	// --- Scene Templates ---
	templates := r.Group("/templates")
	{
		templates.GET("/", h.SceneTemplate.ListMyTemplates)
		templates.GET("/available", h.SceneTemplate.ListAvailableTemplates)
		templates.GET("/:templateID", h.SceneTemplate.GetSceneTemplateByID)
		templates.POST("/", h.SceneTemplate.CreateSceneTemplate)
		templates.PATCH("/:templateID", h.SceneTemplate.UpdateSceneTemplate)
		templates.DELETE("/:templateID", h.SceneTemplate.DeleteTemplate)
	}

	// --- Scene Instances ---
	instances := r.Group("/instances")
	{
		instances.POST("/", h.SceneInstance.CreateInstance)
		instances.GET("/:instanceID", h.SceneInstance.GetInstanceByID)
		instances.PATCH("/:instanceID/actor", h.SceneInstance.UpdateActor)
		instances.PATCH("/:instanceID/initiative", h.SceneInstance.SetInitiative)
		instances.POST("/:instanceID/next-turn", h.SceneInstance.NextTurn)
	}

	// --- Battle ---
	battle := r.Group("/battle")
	{
		battle.POST("/:instanceID/save-result", h.Battle.SaveResult)
	}
}
