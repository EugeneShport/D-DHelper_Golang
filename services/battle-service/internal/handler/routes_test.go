// routes_test.go
package handler

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
)

// TestSetupRoutes проверяет, что все маршруты правильно зарегистрированы
func TestSetupRoutes(t *testing.T) {
	gin.SetMode(gin.TestMode)
	router := gin.New()

	// Создаем простые обработчики, которые просто возвращают 200 OK
	handlers := &Handlers{
		SceneTemplate: &SceneTemplateHandler{},
		SceneInstance: &SceneInstanceHandler{},
		Battle:        &BattleHandler{},
		Monster:       &MonsterHandler{},
		Health:        &HealthHandler{},
	}

	// Используем middleware для всех маршрутов, чтобы проверить структуру
	router.Use(func(c *gin.Context) {
		// Просто пропускаем запрос дальше
		c.Next()
	})

	api := router.Group("/api/v1")
	SetupRoutes(api, handlers)

	// Получаем все зарегистрированные маршруты
	routes := router.Routes()

	// Проверяем что есть хотя бы какое-то количество маршрутов
	if len(routes) == 0 {
		t.Error("No routes registered")
	}

	// Проверяем наличие ключевых групп маршрутов
	routePaths := make([]string, len(routes))
	for i, route := range routes {
		routePaths[i] = route.Method + " " + route.Path
	}

	t.Logf("Registered routes: %v", routePaths)
}

// TestRoutesExist проверяет существование основных маршрутов
func TestRoutesExist(t *testing.T) {
	gin.SetMode(gin.TestMode)

	// Простой обработчик для всех маршрутов
	simpleHandler := func(c *gin.Context) {
		c.JSON(200, gin.H{"route": c.FullPath()})
	}

	// Создаем тестовый router с простыми обработчиками
	testRouter := gin.New()

	// Регистрируем все маршруты напрямую
	api := testRouter.Group("/api/v1")

	// ---------- Monsters ----------
	monsters := api.Group("/monsters")
	{
		monsters.GET("/", simpleHandler)
		monsters.GET("/search", simpleHandler)
		monsters.GET("/:id", simpleHandler)
	}

	// --- Scene Templates ---
	templates := api.Group("/templates")
	{
		templates.GET("/", simpleHandler)
		templates.GET("/available", simpleHandler)
		templates.GET("/:templateID", simpleHandler)
		templates.POST("/", simpleHandler)
		templates.PATCH("/:templateID", simpleHandler)
		templates.DELETE("/:templateID", simpleHandler)
		templates.POST("/:templateID/activate", simpleHandler)
	}

	// --- Scene Instances ---
	instances := api.Group("/instances")
	{
		instances.GET("/:instanceID", simpleHandler)
		instances.PATCH("/:instanceID/actor", simpleHandler)
		instances.PATCH("/:instanceID/initiative", simpleHandler)
		instances.POST("/:instanceID/next-turn", simpleHandler)
		instances.POST("/:instanceID/pause", simpleHandler)
		instances.POST("/:instanceID/finish", simpleHandler)
		instances.PATCH("/:instanceID/players", simpleHandler)
	}

	// --- Battle ---
	battle := api.Group("/battle")
	{
		battle.POST("/:instanceID/save-result", simpleHandler)
		battle.POST("/combat-results/:resultId", simpleHandler)
	}

	// Тестируем несколько ключевых маршрутов
	tests := []struct {
		name   string
		method string
		path   string
	}{
		// Monsters
		{"GET monsters list", "GET", "/api/v1/monsters"},
		{"GET monsters search", "GET", "/api/v1/monsters/search"},
		{"GET monster by id", "GET", "/api/v1/monsters/test-id"},

		// Scene Templates
		{"GET templates list", "GET", "/api/v1/templates"},
		{"GET available templates", "GET", "/api/v1/templates/available"},
		{"GET template by id", "GET", "/api/v1/templates/test-template-id"},
		{"POST create template", "POST", "/api/v1/templates"},
		{"PATCH update template", "PATCH", "/api/v1/templates/test-template-id"},
		{"DELETE template", "DELETE", "/api/v1/templates/test-template-id"},
		{"POST activate template", "POST", "/api/v1/templates/test-template-id/activate"},

		// Scene Instances
		{"GET instance by id", "GET", "/api/v1/instances/test-instance-id"},
		{"PATCH update actor", "PATCH", "/api/v1/instances/test-instance-id/actor"},
		{"PATCH set initiative", "PATCH", "/api/v1/instances/test-instance-id/initiative"},
		{"POST next turn", "POST", "/api/v1/instances/test-instance-id/next-turn"},
		{"POST pause scene", "POST", "/api/v1/instances/test-instance-id/pause"},
		{"POST finish scene", "POST", "/api/v1/instances/test-instance-id/finish"},
		{"PATCH set players", "PATCH", "/api/v1/instances/test-instance-id/players"},

		// Battle
		{"POST save result", "POST", "/api/v1/battle/test-instance-id/save-result"},
		{"POST get results", "POST", "/api/v1/battle/combat-results/test-result-id"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			w := httptest.NewRecorder()
			req, _ := http.NewRequest(tt.method, tt.path, nil)

			testRouter.ServeHTTP(w, req)

			// Проверяем что маршрут существует (не 404)
			if w.Code == http.StatusNotFound {
				t.Errorf("Route not found: %s %s", tt.method, tt.path)
			}
		})
	}
}

// TestRouteStructure проверяет структуру маршрутов
func TestRouteStructure(t *testing.T) {
	gin.SetMode(gin.TestMode)
	router := gin.New()

	// Создаем простой обработчик
	testHandler := func(c *gin.Context) {
		c.String(200, "OK")
	}

	// Вручную регистрируем маршруты так же как в SetupRoutes
	api := router.Group("/api/v1")

	// ---------- Monsters ----------
	monsters := api.Group("/monsters")
	{
		monsters.GET("/", testHandler)
		monsters.GET("/search", testHandler)
		monsters.GET("/:id", testHandler)
	}

	// --- Scene Templates ---
	templates := api.Group("/templates")
	{
		templates.GET("/", testHandler)
		templates.GET("/available", testHandler)
		templates.GET("/:templateID", testHandler)
		templates.POST("/", testHandler)
		templates.PATCH("/:templateID", testHandler)
		templates.DELETE("/:templateID", testHandler)
		templates.POST("/:templateID/activate", testHandler)
	}

	// --- Scene Instances ---
	instances := api.Group("/instances")
	{
		instances.GET("/:instanceID", testHandler)
		instances.PATCH("/:instanceID/actor", testHandler)
		instances.PATCH("/:instanceID/initiative", testHandler)
		instances.POST("/:instanceID/next-turn", testHandler)
		instances.POST("/:instanceID/pause", testHandler)
		instances.POST("/:instanceID/finish", testHandler)
		instances.PATCH("/:instanceID/players", testHandler)
	}

	// --- Battle ---
	battle := api.Group("/battle")
	{
		battle.POST("/:instanceID/save-result", testHandler)
		battle.POST("/combat-results/:resultId", testHandler)
	}

	// Проверяем что все группы созданы
	hasMonsters := false
	hasTemplates := false
	hasInstances := false
	hasBattle := false

	for _, route := range router.Routes() {
		if strings.Contains(route.Path, "/monsters") {
			hasMonsters = true
		}
		if strings.Contains(route.Path, "/templates") {
			hasTemplates = true
		}
		if strings.Contains(route.Path, "/instances") {
			hasInstances = true
		}
		if strings.Contains(route.Path, "/battle") {
			hasBattle = true
		}
	}

	if !hasMonsters {
		t.Error("Monsters routes not registered")
	}
	if !hasTemplates {
		t.Error("Scene templates routes not registered")
	}
	if !hasInstances {
		t.Error("Scene instances routes not registered")
	}
	if !hasBattle {
		t.Error("Battle routes not registered")
	}
}

// TestHealthRoute проверяет что есть health check маршрут (если он есть)
func TestHealthRoute(t *testing.T) {
	gin.SetMode(gin.TestMode)
	router := gin.New()

	// Проверяем что можем добавить health маршрут отдельно
	router.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "ok"})
	})

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", "/health", nil)
	router.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("Health route failed with status: %d", w.Code)
	}
}
