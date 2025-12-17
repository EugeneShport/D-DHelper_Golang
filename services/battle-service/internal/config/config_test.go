// config/config_test.go
package config

import (
	"os"
	"testing"
)

func TestLoad(t *testing.T) {
	// Сохраняем оригинальные переменные окружения
	originalEnv := map[string]string{
		"HTTP_PORT":      os.Getenv("HTTP_PORT"),
		"DATABASE_URL":   os.Getenv("DATABASE_URL"),
		"REDIS_ADDR":     os.Getenv("REDIS_ADDR"),
		"REDIS_PASSWORD": os.Getenv("REDIS_PASSWORD"),
		"REDIS_DB":       os.Getenv("REDIS_DB"),
		"GATEWAY_URL":    os.Getenv("GATEWAY_URL"),
	}

	// Восстанавливаем после теста
	defer func() {
		for key, value := range originalEnv {
			if value != "" {
				os.Setenv(key, value)
			} else {
				os.Unsetenv(key)
			}
		}
	}()

	// Тест 1: Все переменные окружения установлены
	t.Run("All environment variables set", func(t *testing.T) {
		// Устанавливаем тестовые переменные окружения
		os.Setenv("HTTP_PORT", "8082")
		os.Setenv("DATABASE_URL", "postgres://user:pass@localhost:5432/db")
		os.Setenv("REDIS_ADDR", "localhost:6379")
		os.Setenv("REDIS_PASSWORD", "redispass")
		os.Setenv("REDIS_DB", "1")
		os.Setenv("GATEWAY_URL", "http://gateway:8080")

		cfg := Load()

		// Проверяем значения
		if cfg.HTTPPort != "8082" {
			t.Errorf("Expected HTTPPort 8082, got %s", cfg.HTTPPort)
		}
		if cfg.DatabaseURL != "postgres://user:pass@localhost:5432/db" {
			t.Errorf("Expected DatabaseURL 'postgres://user:pass@localhost:5432/db', got %s", cfg.DatabaseURL)
		}
		if cfg.RedisAddr != "localhost:6379" {
			t.Errorf("Expected RedisAddr 'localhost:6379', got %s", cfg.RedisAddr)
		}
		if cfg.RedisPassword != "redispass" {
			t.Errorf("Expected RedisPassword 'redispass', got %s", cfg.RedisPassword)
		}
		if cfg.RedisDB != 1 {
			t.Errorf("Expected RedisDB 1, got %d", cfg.RedisDB)
		}
		if cfg.GatewayURL != "http://gateway:8080" {
			t.Errorf("Expected GatewayURL 'http://gateway:8080', got %s", cfg.GatewayURL)
		}
	})

	// Тест 2: Значения по умолчанию
	t.Run("Default values", func(t *testing.T) {
		// Очищаем переменные окружения
		os.Unsetenv("HTTP_PORT")
		os.Unsetenv("REDIS_DB")

		// Устанавливаем обязательные переменные
		os.Setenv("DATABASE_URL", "postgres://localhost:5432/test")
		os.Setenv("REDIS_ADDR", "localhost:6379")
		os.Setenv("GATEWAY_URL", "http://localhost:8080")

		cfg := Load()

		// Проверяем значения по умолчанию
		if cfg.HTTPPort != "8081" {
			t.Errorf("Expected default HTTPPort 8081, got %s", cfg.HTTPPort)
		}
		if cfg.RedisDB != 0 {
			t.Errorf("Expected default RedisDB 0, got %d", cfg.RedisDB)
		}
	})

	// Тест 3: Пустая строка для REDIS_DB
	t.Run("Empty REDIS_DB value", func(t *testing.T) {
		// Устанавливаем обязательные переменные
		os.Setenv("DATABASE_URL", "postgres://localhost:5432/test")
		os.Setenv("REDIS_ADDR", "localhost:6379")
		os.Setenv("GATEWAY_URL", "http://localhost:8080")

		// Устанавливаем пустой REDIS_DB
		os.Setenv("REDIS_DB", "")

		cfg := Load()

		// Должно использоваться значение по умолчанию 0
		if cfg.RedisDB != 0 {
			t.Errorf("Expected RedisDB 0 for empty string, got %d", cfg.RedisDB)
		}
	})

	// Тест 4: REDIS_DB = 0 (валидное значение)
	t.Run("REDIS_DB zero value", func(t *testing.T) {
		os.Setenv("DATABASE_URL", "postgres://localhost:5432/test")
		os.Setenv("REDIS_ADDR", "localhost:6379")
		os.Setenv("GATEWAY_URL", "http://localhost:8080")
		os.Setenv("REDIS_DB", "0")

		cfg := Load()

		if cfg.RedisDB != 0 {
			t.Errorf("Expected RedisDB 0, got %d", cfg.RedisDB)
		}
	})

	// Тест 5: REDIS_DB отрицательное число (валидное для strconv.Atoi)
	t.Run("REDIS_DB negative value", func(t *testing.T) {
		os.Setenv("DATABASE_URL", "postgres://localhost:5432/test")
		os.Setenv("REDIS_ADDR", "localhost:6379")
		os.Setenv("GATEWAY_URL", "http://localhost:8080")
		os.Setenv("REDIS_DB", "-1")

		cfg := Load()

		// strconv.Atoi примет отрицательное число
		if cfg.RedisDB != -1 {
			t.Errorf("Expected RedisDB -1, got %d", cfg.RedisDB)
		}
	})
}

func TestLoadWithDefaultHTTPPort(t *testing.T) {
	// Сохраняем оригинальные переменные
	originalHTTPPort := os.Getenv("HTTP_PORT")
	defer os.Setenv("HTTP_PORT", originalHTTPPort)

	// Очищаем HTTP_PORT
	os.Unsetenv("HTTP_PORT")

	// Устанавливаем обязательные переменные
	os.Setenv("DATABASE_URL", "postgres://test")
	os.Setenv("REDIS_ADDR", "localhost:6379")
	os.Setenv("GATEWAY_URL", "http://localhost")

	cfg := Load()

	if cfg.HTTPPort != "8081" {
		t.Errorf("Expected default HTTPPort 8081 when not set, got %s", cfg.HTTPPort)
	}
}

func TestLoadWithEnvFiles(t *testing.T) {
	// Этот тест проверяет, что функция пытается загрузить .env файлы
	// Мы не можем проверить успешную загрузку без создания файлов,
	// но можем проверить, что функция не падает

	// Сохраняем и устанавливаем обязательные переменные
	originalEnv := map[string]string{
		"DATABASE_URL": os.Getenv("DATABASE_URL"),
		"REDIS_ADDR":   os.Getenv("REDIS_ADDR"),
		"GATEWAY_URL":  os.Getenv("GATEWAY_URL"),
	}

	defer func() {
		for key, value := range originalEnv {
			if value != "" {
				os.Setenv(key, value)
			}
		}
	}()

	// Устанавливаем минимальные обязательные переменные
	os.Setenv("DATABASE_URL", "postgres://test")
	os.Setenv("REDIS_ADDR", "localhost:6379")
	os.Setenv("GATEWAY_URL", "http://localhost")

	// Просто проверяем, что функция выполняется без паники
	func() {
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("Load panicked: %v", r)
			}
		}()

		cfg := Load()

		// Проверяем, что конфиг создан
		if cfg == nil {
			t.Error("Load should return non-nil Config")
		}

		// Проверяем обязательные поля
		if cfg.DatabaseURL != "postgres://test" {
			t.Errorf("Expected DatabaseURL 'postgres://test', got %s", cfg.DatabaseURL)
		}
		if cfg.RedisAddr != "localhost:6379" {
			t.Errorf("Expected RedisAddr 'localhost:6379', got %s", cfg.RedisAddr)
		}
		if cfg.GatewayURL != "http://localhost" {
			t.Errorf("Expected GatewayURL 'http://localhost', got %s", cfg.GatewayURL)
		}
	}()
}

func TestConfigStruct(t *testing.T) {
	// Тест на правильность структуры конфига
	t.Run("Config struct initialization", func(t *testing.T) {
		cfg := &Config{
			HTTPPort:      "8080",
			DatabaseURL:   "test-db",
			RedisAddr:     "test-redis",
			RedisPassword: "test-pass",
			RedisDB:       2,
			GatewayURL:    "test-gateway",
		}

		// Проверяем все поля
		if cfg.HTTPPort != "8080" {
			t.Errorf("Expected HTTPPort 8080, got %s", cfg.HTTPPort)
		}
		if cfg.DatabaseURL != "test-db" {
			t.Errorf("Expected DatabaseURL 'test-db', got %s", cfg.DatabaseURL)
		}
		if cfg.RedisAddr != "test-redis" {
			t.Errorf("Expected RedisAddr 'test-redis', got %s", cfg.RedisAddr)
		}
		if cfg.RedisPassword != "test-pass" {
			t.Errorf("Expected RedisPassword 'test-pass', got %s", cfg.RedisPassword)
		}
		if cfg.RedisDB != 2 {
			t.Errorf("Expected RedisDB 2, got %d", cfg.RedisDB)
		}
		if cfg.GatewayURL != "test-gateway" {
			t.Errorf("Expected GatewayURL 'test-gateway', got %s", cfg.GatewayURL)
		}
	})

	// Тест на нулевые значения
	t.Run("Config zero values", func(t *testing.T) {
		cfg := &Config{}

		if cfg.HTTPPort != "" {
			t.Error("HTTPPort should be empty by default")
		}
		if cfg.DatabaseURL != "" {
			t.Error("DatabaseURL should be empty by default")
		}
		if cfg.RedisAddr != "" {
			t.Error("RedisAddr should be empty by default")
		}
		if cfg.RedisPassword != "" {
			t.Error("RedisPassword should be empty by default")
		}
		if cfg.RedisDB != 0 {
			t.Error("RedisDB should be 0 by default")
		}
		if cfg.GatewayURL != "" {
			t.Error("GatewayURL should be empty by default")
		}
	})
}
