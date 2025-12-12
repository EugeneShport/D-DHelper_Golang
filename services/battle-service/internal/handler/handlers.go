package handler

import "battle-service/internal/service"

type Handlers struct {
	SceneTemplate *SceneTemplateHandler
	SceneInstance *SceneInstanceHandler
	Battle        *BattleHandler
}

func NewHandlers(
	sceneService *service.SceneService,
	instanceService *service.InstanceService,
	battleService *service.BattleService,
) *Handlers {
	return &Handlers{
		SceneTemplate: NewSceneTemplateHandler(sceneService),
		SceneInstance: NewSceneInstanceHandler(instanceService),
		Battle:        NewBattleHandler(battleService, instanceService),
	}
}
