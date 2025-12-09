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
		scene.GET("/battle", h.Battle.GetBattle)    // Возвращает полное состояние битвы (использует кэш)
		scene.POST("/start", h.Battle.StartBattle)  // Начало битвы (все объекты из сцены переносятся в кеш)
		scene.POST("/next-turn", h.Battle.NextTurn) // Переход к следующему турну
		scene.POST("/pause", h.Battle.PauseBattle)  // Поставить игру на паузу (наверное сохранение из кеша в БД)
		scene.POST("/complete", h.Battle.EndBattle) // Окончание битвы (сохранение в БД)
	}

	// HP участника
	r.PATCH("/participants/:id/hp", h.Participant.UpdateParticipantHP)

}
