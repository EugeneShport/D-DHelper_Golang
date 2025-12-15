package handler

import (
	"battle-service/internal/clients"
	"battle-service/internal/service"
)

type Handlers struct {
	SceneTemplate *SceneTemplateHandler
	SceneInstance *SceneInstanceHandler
	Battle        *BattleHandler
	Monster       *MonsterHandler
	Health        *HealthHandler
}

func NewHandlers(
	sceneService *service.SceneService,
	instanceService *service.InstanceService,
	battleService *service.BattleService,
	gatewayClient clients.GatewayClient,
) *Handlers {
	return &Handlers{
		SceneTemplate: NewSceneTemplateHandler(sceneService),
		SceneInstance: NewSceneInstanceHandler(instanceService),
		Battle:        NewBattleHandler(battleService, instanceService),
		Monster:       NewMonsterHandler(battleService, gatewayClient),
	}
}
