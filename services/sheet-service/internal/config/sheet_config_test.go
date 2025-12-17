// sheet_config_test.go

package config

import (
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestLoadConfig_DefaultValues(t *testing.T) {
	// Сохраняем оригинальные переменные окружения
	originalHTTPPort := os.Getenv("HTTP_PORT")
	originalDatabaseURL := os.Getenv("DATABASE_URL")

	// Очищаем переменные окружения
	os.Unsetenv("HTTP_PORT")
	os.Unsetenv("DATABASE_URL")

	// Восстанавливаем переменные после теста
	defer func() {
		if originalHTTPPort != "" {
			os.Setenv("HTTP_PORT", originalHTTPPort)
		} else {
			os.Unsetenv("HTTP_PORT")
		}
		if originalDatabaseURL != "" {
			os.Setenv("DATABASE_URL", originalDatabaseURL)
		} else {
			os.Unsetenv("DATABASE_URL")
		}
	}()

	// Тест: когда HTTP_PORT не установлен, должен быть дефолт 8082
	// Без DATABASE_URL вызовет log.Fatal, поэтому устанавливаем его
	os.Setenv("DATABASE_URL", "postgres://user:pass@localhost:5432/testdb")

	config := Load()

	assert.Equal(t, "8082", config.HTTPPort)
	assert.Equal(t, "postgres://user:pass@localhost:5432/testdb", config.DatabaseURL)
}

func TestLoadConfig_CustomValues(t *testing.T) {
	// Сохраняем оригинальные переменные окружения
	originalHTTPPort := os.Getenv("HTTP_PORT")
	originalDatabaseURL := os.Getenv("DATABASE_URL")

	// Восстанавливаем переменные после теста
	defer func() {
		if originalHTTPPort != "" {
			os.Setenv("HTTP_PORT", originalHTTPPort)
		} else {
			os.Unsetenv("HTTP_PORT")
		}
		if originalDatabaseURL != "" {
			os.Setenv("DATABASE_URL", originalDatabaseURL)
		} else {
			os.Unsetenv("DATABASE_URL")
		}
	}()

	// Устанавливаем кастомные значения
	os.Setenv("HTTP_PORT", "9090")
	os.Setenv("DATABASE_URL", "postgres://custom:pass@localhost:5432/mydb")

	config := Load()

	assert.Equal(t, "9090", config.HTTPPort)
	assert.Equal(t, "postgres://custom:pass@localhost:5432/mydb", config.DatabaseURL)
}

func TestConfig_StructFields(t *testing.T) {
	// Простой тест структуры Config
	config := &Config{
		HTTPPort:    "8080",
		DatabaseURL: "test://url",
	}

	assert.Equal(t, "8080", config.HTTPPort)
	assert.Equal(t, "test://url", config.DatabaseURL)
}
