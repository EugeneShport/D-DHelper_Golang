// gateway_client_test.go
package clients

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
)

// Вспомогательная структура для тестового монстра
type testMonster struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	MaxHP       int    `json:"maxHP"`
	AC          int    `json:"ac"`
	Str         int    `json:"str"`
	Dex         int    `json:"dex"`
	Con         int    `json:"con"`
	Int         int    `json:"int"`
	Wis         int    `json:"wis"`
	Cha         int    `json:"cha"`
	Experience  int    `json:"experience"`
	Description string `json:"description"`
}

var testMonsters = []testMonster{
	{
		ID:          "123e4567-e89b-12d3-a456-426614174000",
		Name:        "Goblin",
		MaxHP:       7,
		AC:          15,
		Str:         8,
		Dex:         14,
		Con:         10,
		Int:         10,
		Wis:         8,
		Cha:         8,
		Experience:  50,
		Description: "A small, sneaky creature",
	},
	{
		ID:          "123e4567-e89b-12d3-a456-426614174001",
		Name:        "Orc",
		MaxHP:       15,
		AC:          13,
		Str:         16,
		Dex:         12,
		Con:         16,
		Int:         7,
		Wis:         11,
		Cha:         10,
		Experience:  100,
		Description: "A brutish warrior",
	},
	{
		ID:          "123e4567-e89b-12d3-a456-426614174002",
		Name:        "Dragon",
		MaxHP:       200,
		AC:          18,
		Str:         23,
		Dex:         10,
		Con:         21,
		Int:         14,
		Wis:         13,
		Cha:         17,
		Experience:  18000,
		Description: "A fearsome ancient dragon",
	},
}

// setupTestServer создает тестовый HTTP-сервер
func setupTestServer() *httptest.Server {
	mux := http.NewServeMux()

	// Эндпоинт для получения всех монстров
	mux.HandleFunc("/v1/monsters", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(testMonsters)
	})

	// Эндпоинт для получения конкретного монстра по ID
	mux.HandleFunc("/v1/monsters/", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
			return
		}

		pathParts := strings.Split(r.URL.Path, "/")
		if len(pathParts) < 4 {
			http.Error(w, "Invalid path", http.StatusBadRequest)
			return
		}

		monsterID := pathParts[3]
		w.Header().Set("Content-Type", "application/json")

		for _, monster := range testMonsters {
			if monster.ID == monsterID {
				json.NewEncoder(w).Encode(monster)
				return
			}
		}

		http.Error(w, `{"error":"Monster not found"}`, http.StatusNotFound)
	})

	return httptest.NewServer(mux)
}

// TestNewAPIGatewayClient тестирует создание клиента
func TestNewAPIGatewayClient(t *testing.T) {
	tests := []struct {
		name    string
		baseURL string
		wantErr bool
	}{
		{
			name:    "Valid URL",
			baseURL: "http://localhost:8080",
			wantErr: false,
		},
		{
			name:    "Valid URL with trailing slash",
			baseURL: "http://localhost:8080/",
			wantErr: false,
		},
		{
			name:    "Invalid URL",
			baseURL: "://invalid",
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			client, err := NewAPIGatewayClient(tt.baseURL)

			if tt.wantErr {
				if err == nil {
					t.Errorf("NewAPIGatewayClient() expected error, got nil")
				}
				if client != nil {
					t.Errorf("NewAPIGatewayClient() expected nil client when error")
				}
			} else {
				if err != nil {
					t.Errorf("NewAPIGatewayClient() unexpected error: %v", err)
				}
				if client == nil {
					t.Errorf("NewAPIGatewayClient() returned nil client without error")
				}
			}
		})
	}
}

// TestAPIGatewayClient_GetMonster тестирует получение монстра по ID
func TestAPIGatewayClient_GetMonster(t *testing.T) {
	server := setupTestServer()
	defer server.Close()

	client, err := NewAPIGatewayClient(server.URL)
	if err != nil {
		t.Fatalf("Failed to create client: %v", err)
	}

	ctx := context.Background()

	// Тест 1: Получение существующего монстра
	existingID := uuid.MustParse("123e4567-e89b-12d3-a456-426614174000")
	monster, err := client.GetMonster(ctx, existingID)

	if err != nil {
		t.Errorf("GetMonster() returned error: %v", err)
	}
	if monster == nil {
		t.Fatal("GetMonster() returned nil monster")
	}
	if monster.Name != "Goblin" {
		t.Errorf("GetMonster() expected name 'Goblin', got '%s'", monster.Name)
	}
	if monster.MaxHP != 7 {
		t.Errorf("GetMonster() expected MaxHP 7, got %d", monster.MaxHP)
	}
	if monster.Experience != 50 {
		t.Errorf("GetMonster() expected Experience 50, got %d", monster.Experience)
	}

	// Тест 2: Получение несуществующего монстра
	nonExistingID := uuid.MustParse("00000000-0000-0000-0000-000000000000")
	monster, err = client.GetMonster(ctx, nonExistingID)

	if err == nil {
		t.Error("GetMonster() expected error for non-existing monster")
	}
	if monster != nil {
		t.Error("GetMonster() expected nil monster for non-existing ID")
	}
}

// TestAPIGatewayClient_GetAllMonsters тестирует получение всех монстров
func TestAPIGatewayClient_GetAllMonsters(t *testing.T) {
	server := setupTestServer()
	defer server.Close()

	client, err := NewAPIGatewayClient(server.URL)
	if err != nil {
		t.Fatalf("Failed to create client: %v", err)
	}

	ctx := context.Background()
	monsters, err := client.GetAllMonsters(ctx)

	if err != nil {
		t.Fatalf("GetAllMonsters() returned error: %v", err)
	}

	if len(monsters) != len(testMonsters) {
		t.Errorf("GetAllMonsters() expected %d monsters, got %d", len(testMonsters), len(monsters))
	}

	// Проверяем, что данные соответствуют тестовым
	for i, monster := range monsters {
		if monster.Name != testMonsters[i].Name {
			t.Errorf("Monster %d: expected name '%s', got '%s'", i, testMonsters[i].Name, monster.Name)
		}
		if monster.Experience != testMonsters[i].Experience {
			t.Errorf("Monster %d: expected experience %d, got %d", i, testMonsters[i].Experience, monster.Experience)
		}

		// Проверяем, что ID правильно преобразован
		expectedID, _ := uuid.Parse(testMonsters[i].ID)
		if monster.ID != expectedID {
			t.Errorf("Monster %d: expected ID %s, got %s", i, expectedID, monster.ID)
		}
	}
}

// TestAPIGatewayClient_ValidateMonster тестирует валидацию монстра
func TestAPIGatewayClient_ValidateMonster(t *testing.T) {
	server := setupTestServer()
	defer server.Close()

	client, err := NewAPIGatewayClient(server.URL)
	if err != nil {
		t.Fatalf("Failed to create client: %v", err)
	}

	ctx := context.Background()

	tests := []struct {
		name      string
		monsterID uuid.UUID
		expected  bool
	}{
		{
			name:      "Valid existing monster",
			monsterID: uuid.MustParse("123e4567-e89b-12d3-a456-426614174001"),
			expected:  true,
		},
		{
			name:      "Non-existing monster",
			monsterID: uuid.MustParse("00000000-0000-0000-0000-000000000000"),
			expected:  false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			valid, err := client.ValidateMonster(ctx, tt.monsterID)

			if err != nil {
				t.Errorf("ValidateMonster() unexpected error: %v", err)
				return
			}

			if valid != tt.expected {
				t.Errorf("ValidateMonster() expected %v, got %v", tt.expected, valid)
			}
		})
	}
}

// TestAPIGatewayClient_NetworkErrors тестирует обработку сетевых ошибок
func TestAPIGatewayClient_NetworkErrors(t *testing.T) {
	// Создаем сервер, который сразу закрываем, чтобы эмулировать сетевую ошибку
	server := setupTestServer()
	server.Close() // Немедленно закрываем сервер

	client, err := NewAPIGatewayClient(server.URL)
	if err != nil {
		t.Fatalf("Failed to create client: %v", err)
	}

	ctx := context.Background()
	monsterID := uuid.MustParse("123e4567-e89b-12d3-a456-426614174000")

	// Тестируем различные методы с отключенным сервером
	tests := []struct {
		name string
		test func() error
	}{
		{
			name: "GetMonster network error",
			test: func() error {
				_, err := client.GetMonster(ctx, monsterID)
				return err
			},
		},
		{
			name: "GetAllMonsters network error",
			test: func() error {
				_, err := client.GetAllMonsters(ctx)
				return err
			},
		},
		{
			name: "ValidateMonster network error",
			test: func() error {
				_, err := client.ValidateMonster(ctx, monsterID)
				return err
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.test()
			if err == nil {
				t.Error("Expected network error, got nil")
			}
		})
	}
}

// TestAPIGatewayClient_ServerError тестирует обработку ошибок сервера
func TestAPIGatewayClient_ServerError(t *testing.T) {
	// Создаем сервер, который возвращает 500 ошибку
	errorServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
		fmt.Fprint(w, "Internal Server Error")
	}))
	defer errorServer.Close()

	client, err := NewAPIGatewayClient(errorServer.URL)
	if err != nil {
		t.Fatalf("Failed to create client: %v", err)
	}

	ctx := context.Background()
	monsterID := uuid.MustParse("123e4567-e89b-12d3-a456-426614174000")

	_, err = client.GetMonster(ctx, monsterID)
	if err == nil {
		t.Error("Expected server error, got nil")
	}
}

// TestAPIGatewayClient_InvalidJSON тестирует обработку невалидных ответов
func TestAPIGatewayClient_InvalidJSON(t *testing.T) {
	// Создаем сервер, который возвращает невалидный JSON
	invalidJSONServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		// Невалидный JSON
		fmt.Fprint(w, `{invalid json}`)
	}))
	defer invalidJSONServer.Close()

	client, err := NewAPIGatewayClient(invalidJSONServer.URL)
	if err != nil {
		t.Fatalf("Failed to create client: %v", err)
	}

	ctx := context.Background()

	_, err = client.GetAllMonsters(ctx)
	if err == nil {
		t.Error("Expected JSON decode error, got nil")
	}
}

// TestAPIGatewayClient_ContextCancellation тестирует отмену контекста
func TestAPIGatewayClient_ContextCancellation(t *testing.T) {
	// Создаем медленный сервер
	slowServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Ждем дольше, чем отменяем контекст
		time.Sleep(100 * time.Millisecond)
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(testMonsters[0])
	}))
	defer slowServer.Close()

	client, err := NewAPIGatewayClient(slowServer.URL)
	if err != nil {
		t.Fatalf("Failed to create client: %v", err)
	}

	ctx, cancel := context.WithCancel(context.Background())
	monsterID := uuid.MustParse("123e4567-e89b-12d3-a456-426614174000")

	// Отменяем контекст сразу
	cancel()

	_, err = client.GetMonster(ctx, monsterID)
	if err == nil {
		t.Error("Expected context cancellation error, got nil")
	}
}
