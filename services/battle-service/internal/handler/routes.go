package handler

import "github.com/gin-gonic/gin"

func SetupRoutes(r *gin.RouterGroup, h *Handlers) {
	// Монстры
	r.GET("/monsters", h.Monster.GetMonsters)
	r.GET("/monsters/:id", h.Monster.GetMonster)
	r.GET("/monsters/search", h.Monster.SearchMonsters)

	// Сцены
	r.GET("/scenes", h.Scene.GetScenes)
	r.POST("/scenes", h.Scene.CreateScene)
	r.GET("/scenes/:id", h.Scene.GetScene)
	r.PATCH("/scenes/:id", h.Scene.UpdateScene)
	r.DELETE("/scenes/:id", h.Scene.DeleteScene)

	// Участники сцены
	r.GET("/scenes/:id/participants", h.Participant.GetParticipants)

	// Битва
	scene := r.Group("/scenes/:id")
	{
		scene.POST("/start", h.Battle.StartBattle)
		scene.GET("/battle", h.Battle.GetBattle)
		scene.POST("/next-turn", h.Battle.NextTurn)
		scene.POST("/pause", h.Battle.PauseBattle)
		scene.POST("/complete", h.Battle.EndBattle)
	}

	// HP участника
	r.PATCH("/participants/:id/hp", h.Participant.UpdateParticipantHP)

}
