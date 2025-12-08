package handler

type Handlers struct {
	Battle      *BattleHandler
	Scene       *SceneHandler
	Participant *ParticipantHandler
	Monster     *MonsterHandler
	Health      *HealthHandler
}
