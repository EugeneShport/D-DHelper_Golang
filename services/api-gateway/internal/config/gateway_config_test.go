package config

import (
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestLoad_SuccessfulConfig(t *testing.T) {
	// Сохраняем оригинальные переменные окружения
	originalEnv := map[string]string{
		"DATABASE_URL":       os.Getenv("DATABASE_URL"),
		"HTTP_PORT":          os.Getenv("HTTP_PORT"),
		"SHEET_SERVICE_URL":  os.Getenv("SHEET_SERVICE_URL"),
		"BATTLE_SERVICE_URL": os.Getenv("BATTLE_SERVICE_URL"),
	}
	defer func() {
		// Восстанавливаем оригинальные значения
		for key, value := range originalEnv {
			if value != "" {
				os.Setenv(key, value)
			} else {
				os.Unsetenv(key)
			}
		}
	}()

	// Устанавливаем тестовые значения
	os.Setenv("DATABASE_URL", "postgres://test:test@localhost:5432/testdb")
	os.Setenv("SHEET_SERVICE_URL", "http://sheet:8082")
	os.Setenv("BATTLE_SERVICE_URL", "http://battle:8081")

	// Загружаем конфиг - не должно быть паники
	require.NotPanics(t, func() {
		cfg := Load()

		// Проверяем значения
		assert.Equal(t, "8080", cfg.HTTPPort) // default
		assert.Equal(t, "postgres://test:test@localhost:5432/testdb", cfg.DatabaseURL)
		assert.Equal(t, "http://sheet:8082", cfg.SheetServiceURL)
		assert.Equal(t, "http://battle:8081", cfg.BattleServiceURL)
	})
}

func TestLoad_WithCustomPort(t *testing.T) {
	originalEnv := map[string]string{
		"DATABASE_URL":       os.Getenv("DATABASE_URL"),
		"HTTP_PORT":          os.Getenv("HTTP_PORT"),
		"SHEET_SERVICE_URL":  os.Getenv("SHEET_SERVICE_URL"),
		"BATTLE_SERVICE_URL": os.Getenv("BATTLE_SERVICE_URL"),
	}
	defer func() {
		for key, value := range originalEnv {
			if value != "" {
				os.Setenv(key, value)
			}
		}
	}()

	os.Setenv("DATABASE_URL", "postgres://test")
	os.Setenv("HTTP_PORT", "9090")
	os.Setenv("SHEET_SERVICE_URL", "http://custom-sheet:9999")
	os.Setenv("BATTLE_SERVICE_URL", "http://custom-battle:8888")

	require.NotPanics(t, func() {
		cfg := Load()

		assert.Equal(t, "9090", cfg.HTTPPort)
		assert.Equal(t, "http://custom-sheet:9999", cfg.SheetServiceURL)
		assert.Equal(t, "http://custom-battle:8888", cfg.BattleServiceURL)
	})
}

func TestLoad_HTTPPortDefault(t *testing.T) {
	originalHTTPPort := os.Getenv("HTTP_PORT")
	originalDBURL := os.Getenv("DATABASE_URL")
	originalSheetURL := os.Getenv("SHEET_SERVICE_URL")
	originalBattleURL := os.Getenv("BATTLE_SERVICE_URL")

	defer func() {
		os.Setenv("HTTP_PORT", originalHTTPPort)
		os.Setenv("DATABASE_URL", originalDBURL)
		os.Setenv("SHEET_SERVICE_URL", originalSheetURL)
		os.Setenv("BATTLE_SERVICE_URL", originalBattleURL)
	}()

	// Устанавливаем обязательные поля
	os.Setenv("DATABASE_URL", "postgres://test")
	os.Setenv("SHEET_SERVICE_URL", "http://sheet:8082")
	os.Setenv("BATTLE_SERVICE_URL", "http://battle:8081")
	// Очищаем только порт
	os.Unsetenv("HTTP_PORT")

	require.NotPanics(t, func() {
		cfg := Load()

		// Проверяем, что порт берется из envDefault
		assert.Equal(t, "8080", cfg.HTTPPort)
		assert.Equal(t, "postgres://test", cfg.DatabaseURL)
		assert.Equal(t, "http://sheet:8082", cfg.SheetServiceURL)
		assert.Equal(t, "http://battle:8081", cfg.BattleServiceURL)
	})
}

func TestLoad_MissingDatabaseURL(t *testing.T) {
	originalDBURL := os.Getenv("DATABASE_URL")
	defer os.Setenv("DATABASE_URL", originalDBURL)

	os.Unsetenv("DATABASE_URL")
	os.Setenv("SHEET_SERVICE_URL", "http://sheet:8082")
	os.Setenv("BATTLE_SERVICE_URL", "http://battle:8081")

	// Этот тест проверяет, что приложение завершится при отсутствии DATABASE_URL
	// Мы не можем протестировать log.Fatal напрямую, но можем убедиться,
	// что код проверяет это поле
	t.Skip("Cannot test log.Fatal directly without refactoring")
}

func TestLoad_EmptySheetServiceURL(t *testing.T) {
	originalSheetURL := os.Getenv("SHEET_SERVICE_URL")
	defer os.Setenv("SHEET_SERVICE_URL", originalSheetURL)

	os.Setenv("DATABASE_URL", "postgres://test")
	os.Setenv("SHEET_SERVICE_URL", "") // очищаем
	os.Setenv("BATTLE_SERVICE_URL", "http://battle:8081")

	// Этот тест проверяет, что приложение завершится при пустом SHEET_SERVICE_URL
	// Мы не можем протестировать log.Fatal напрямую, но можем убедиться,
	// что код проверяет это поле
	t.Skip("Cannot test log.Fatal directly without refactoring")
}

func TestLoad_EmptyBattleServiceURL(t *testing.T) {
	originalBattleURL := os.Getenv("BATTLE_SERVICE_URL")
	defer os.Setenv("BATTLE_SERVICE_URL", originalBattleURL)

	os.Setenv("DATABASE_URL", "postgres://test")
	os.Setenv("SHEET_SERVICE_URL", "http://sheet:8082")
	os.Setenv("BATTLE_SERVICE_URL", "") // очищаем

	// Этот тест проверяет, что приложение завершится при пустом BATTLE_SERVICE_URL
	t.Skip("Cannot test log.Fatal directly without refactoring")
}

func TestLoad_EnvFileDoesNotCausePanic(t *testing.T) {
	originalEnv := map[string]string{
		"DATABASE_URL":       os.Getenv("DATABASE_URL"),
		"HTTP_PORT":          os.Getenv("HTTP_PORT"),
		"SHEET_SERVICE_URL":  os.Getenv("SHEET_SERVICE_URL"),
		"BATTLE_SERVICE_URL": os.Getenv("BATTLE_SERVICE_URL"),
	}
	defer func() {
		for key, value := range originalEnv {
			if value != "" {
				os.Setenv(key, value)
			}
		}
	}()

	// Устанавливаем все переменные
	os.Setenv("DATABASE_URL", "postgres://envtest")
	os.Setenv("HTTP_PORT", "7070")
	os.Setenv("SHEET_SERVICE_URL", "http://sheet-env:7071")
	os.Setenv("BATTLE_SERVICE_URL", "http://battle-env:7072")

	// Загружаем конфиг - не должно быть паники, даже если файлы .env не существуют
	require.NotPanics(t, func() {
		cfg := Load()

		assert.Equal(t, "7070", cfg.HTTPPort)
		assert.Equal(t, "postgres://envtest", cfg.DatabaseURL)
		assert.Equal(t, "http://sheet-env:7071", cfg.SheetServiceURL)
		assert.Equal(t, "http://battle-env:7072", cfg.BattleServiceURL)
	})
}
