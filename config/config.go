// Package config provides centralized configuration management for the KBTG Backend API.
// This package implements the 12-Factor App methodology for configuration,
// supporting environment-based settings with sensible defaults and validation.
package config

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

// Config holds all configuration values for the application.
// It supports loading from environment variables with validation and defaults.
//
// Configuration follows the 12-Factor App methodology:
//   - Store config in environment variables
//   - Strict separation of config from code
//   - Environment-specific configurations
//   - Validation of required settings
type Config struct {
	// Application settings
	App AppConfig `json:"app"`

	// Server settings
	Server ServerConfig `json:"server"`

	// Database settings
	Database DatabaseConfig `json:"database"`

	// Security settings
	Security SecurityConfig `json:"security"`

	// External services
	External ExternalConfig `json:"external"`

	// Logging settings
	Logging LoggingConfig `json:"logging"`

	// Features flags
	Features FeatureConfig `json:"features"`
}

// AppConfig contains application-level configuration.
type AppConfig struct {
	Name        string `json:"name"`
	Version     string `json:"version"`
	Environment string `json:"environment"` // development, staging, production
	Debug       bool   `json:"debug"`
}

// ServerConfig contains HTTP server configuration.
type ServerConfig struct {
	Port            int           `json:"port"`
	Host            string        `json:"host"`
	ReadTimeout     time.Duration `json:"read_timeout"`
	WriteTimeout    time.Duration `json:"write_timeout"`
	IdleTimeout     time.Duration `json:"idle_timeout"`
	ShutdownTimeout time.Duration `json:"shutdown_timeout"`
	MaxConnections  int           `json:"max_connections"`
}

// DatabaseConfig contains database connection configuration.
type DatabaseConfig struct {
	Type         string        `json:"type"`     // sqlite, postgres, mysql
	Host         string        `json:"host"`     // Database host
	Port         int           `json:"port"`     // Database port
	Name         string        `json:"name"`     // Database name
	User         string        `json:"user"`     // Database user
	Password     string        `json:"password"` // Database password
	SSLMode      string        `json:"ssl_mode"` // SSL mode for PostgreSQL
	Path         string        `json:"path"`     // SQLite file path
	MaxOpenConns int           `json:"max_open_conns"`
	MaxIdleConns int           `json:"max_idle_conns"`
	MaxLifetime  time.Duration `json:"max_lifetime"`
}

// SecurityConfig contains security-related configuration.
type SecurityConfig struct {
	JWTSecret   string          `json:"jwt_secret"`
	JWTExpiry   time.Duration   `json:"jwt_expiry"`
	APIKey      string          `json:"api_key"`
	CORSOrigins []string        `json:"cors_origins"`
	RateLimit   RateLimitConfig `json:"rate_limit"`
	TLS         TLSConfig       `json:"tls"`
}

// RateLimitConfig contains rate limiting configuration.
type RateLimitConfig struct {
	Enabled  bool          `json:"enabled"`
	Requests int           `json:"requests"`
	Window   time.Duration `json:"window"`
}

// TLSConfig contains TLS/SSL configuration.
type TLSConfig struct {
	Enabled  bool   `json:"enabled"`
	CertFile string `json:"cert_file"`
	KeyFile  string `json:"key_file"`
}

// ExternalConfig contains external service configuration.
type ExternalConfig struct {
	Redis RedisConfig `json:"redis"`
	SMTP  SMTPConfig  `json:"smtp"`
}

// RedisConfig contains Redis connection configuration.
type RedisConfig struct {
	Host     string `json:"host"`
	Port     int    `json:"port"`
	Password string `json:"password"`
	DB       int    `json:"db"`
	URL      string `json:"url"`
}

// SMTPConfig contains email service configuration.
type SMTPConfig struct {
	Host     string `json:"host"`
	Port     int    `json:"port"`
	Username string `json:"username"`
	Password string `json:"password"`
	From     string `json:"from"`
}

// LoggingConfig contains logging configuration.
type LoggingConfig struct {
	Level      string `json:"level"`       // debug, info, warn, error
	Format     string `json:"format"`      // json, text
	Output     string `json:"output"`      // stdout, file, both
	FilePath   string `json:"file_path"`   // Log file path
	MaxSize    string `json:"max_size"`    // Maximum size before rotation
	MaxBackups int    `json:"max_backups"` // Number of backup files to keep
	MaxAge     int    `json:"max_age"`     // Maximum age in days
	Compress   bool   `json:"compress"`    // Compress rotated files
}

// FeatureConfig contains feature flags.
type FeatureConfig struct {
	UserRegistration   bool `json:"user_registration"`
	PointTransfers     bool `json:"point_transfers"`
	EmailNotifications bool `json:"email_notifications"`
	Analytics          bool `json:"analytics"`
	RateLimiting       bool `json:"rate_limiting"`
}

// Load creates a new Config instance from environment variables.
// It provides sensible defaults for all settings and validates required configurations.
//
// Returns:
//   - *Config: loaded configuration
//   - error: nil on success, validation error otherwise
func Load() (*Config, error) {
	config := &Config{
		App: AppConfig{
			Name:        getEnv("APP_NAME", "kbtg-backend"),
			Version:     getEnv("VERSION", "dev"),
			Environment: getEnv("ENVIRONMENT", "development"),
			Debug:       getEnvAsBool("DEBUG_MODE", false),
		},
		Server: ServerConfig{
			Port:            getEnvAsInt("PORT", 3000),
			Host:            getEnv("HOST", "0.0.0.0"),
			ReadTimeout:     getEnvAsDuration("READ_TIMEOUT", 30*time.Second),
			WriteTimeout:    getEnvAsDuration("WRITE_TIMEOUT", 30*time.Second),
			IdleTimeout:     getEnvAsDuration("IDLE_TIMEOUT", 120*time.Second),
			ShutdownTimeout: getEnvAsDuration("SHUTDOWN_TIMEOUT", 10*time.Second),
			MaxConnections:  getEnvAsInt("MAX_CONNECTIONS", 100),
		},
		Database: DatabaseConfig{
			Type:         getEnv("DB_TYPE", "sqlite"),
			Host:         getEnv("DB_HOST", "localhost"),
			Port:         getEnvAsInt("DB_PORT", 5432),
			Name:         getEnv("DB_NAME", "kbtg_backend"),
			User:         getEnv("DB_USER", "kbtg"),
			Password:     getEnv("DB_PASSWORD", ""),
			SSLMode:      getEnv("DB_SSL_MODE", "disable"),
			Path:         getEnv("DB_PATH", "./data/users.db"),
			MaxOpenConns: getEnvAsInt("DB_MAX_OPEN_CONNS", 25),
			MaxIdleConns: getEnvAsInt("DB_MAX_IDLE_CONNS", 5),
			MaxLifetime:  getEnvAsDuration("DB_MAX_LIFETIME", 5*time.Minute),
		},
		Security: SecurityConfig{
			JWTSecret:   getEnv("JWT_SECRET", "default-jwt-secret"),
			JWTExpiry:   getEnvAsDuration("JWT_EXPIRY", 24*time.Hour),
			APIKey:      getEnv("API_KEY", "default-api-key"),
			CORSOrigins: getEnvAsSlice("CORS_ORIGINS", []string{"*"}),
			RateLimit: RateLimitConfig{
				Enabled:  getEnvAsBool("RATE_LIMIT_ENABLED", true),
				Requests: getEnvAsInt("RATE_LIMIT_REQUESTS", 100),
				Window:   getEnvAsDuration("RATE_LIMIT_WINDOW", time.Minute),
			},
			TLS: TLSConfig{
				Enabled:  getEnvAsBool("TLS_ENABLED", false),
				CertFile: getEnv("TLS_CERT_FILE", ""),
				KeyFile:  getEnv("TLS_KEY_FILE", ""),
			},
		},
		External: ExternalConfig{
			Redis: RedisConfig{
				Host:     getEnv("REDIS_HOST", "localhost"),
				Port:     getEnvAsInt("REDIS_PORT", 6379),
				Password: getEnv("REDIS_PASSWORD", ""),
				DB:       getEnvAsInt("REDIS_DB", 0),
				URL:      getEnv("REDIS_URL", ""),
			},
			SMTP: SMTPConfig{
				Host:     getEnv("SMTP_HOST", ""),
				Port:     getEnvAsInt("SMTP_PORT", 587),
				Username: getEnv("SMTP_USERNAME", ""),
				Password: getEnv("SMTP_PASSWORD", ""),
				From:     getEnv("SMTP_FROM", "noreply@kbtg.tech"),
			},
		},
		Logging: LoggingConfig{
			Level:      getEnv("LOG_LEVEL", "info"),
			Format:     getEnv("LOG_FORMAT", "json"),
			Output:     getEnv("LOG_OUTPUT", "stdout"),
			FilePath:   getEnv("LOG_FILE_PATH", "/app/logs/app.log"),
			MaxSize:    getEnv("LOG_MAX_SIZE", "100MB"),
			MaxBackups: getEnvAsInt("LOG_MAX_BACKUPS", 5),
			MaxAge:     getEnvAsInt("LOG_MAX_AGE", 30),
			Compress:   getEnvAsBool("LOG_COMPRESS", true),
		},
		Features: FeatureConfig{
			UserRegistration:   getEnvAsBool("FEATURE_USER_REGISTRATION", true),
			PointTransfers:     getEnvAsBool("FEATURE_POINT_TRANSFERS", true),
			EmailNotifications: getEnvAsBool("FEATURE_EMAIL_NOTIFICATIONS", false),
			Analytics:          getEnvAsBool("FEATURE_ANALYTICS", true),
			RateLimiting:       getEnvAsBool("FEATURE_RATE_LIMITING", true),
		},
	}

	// Validate configuration
	if err := config.Validate(); err != nil {
		return nil, fmt.Errorf("configuration validation failed: %w", err)
	}

	return config, nil
}

// Validate performs validation on the loaded configuration.
// It checks for required fields and validates field values.
//
// Returns:
//   - error: nil if valid, error describing validation failure otherwise
func (c *Config) Validate() error {
	// Validate environment
	validEnvs := map[string]bool{
		"development": true,
		"staging":     true,
		"production":  true,
	}
	if !validEnvs[c.App.Environment] {
		return fmt.Errorf("invalid environment: %s", c.App.Environment)
	}

	// Validate server port
	if c.Server.Port < 1 || c.Server.Port > 65535 {
		return fmt.Errorf("invalid server port: %d", c.Server.Port)
	}

	// Validate database type
	validDBTypes := map[string]bool{
		"sqlite":   true,
		"postgres": true,
		"mysql":    true,
	}
	if !validDBTypes[c.Database.Type] {
		return fmt.Errorf("invalid database type: %s", c.Database.Type)
	}

	// Validate security settings for production
	if c.App.Environment == "production" {
		if c.Security.JWTSecret == "default-jwt-secret" {
			return fmt.Errorf("default JWT secret is not allowed in production")
		}
		if c.Security.APIKey == "default-api-key" {
			return fmt.Errorf("default API key is not allowed in production")
		}
		if c.Database.Type != "sqlite" && c.Database.Password == "" {
			return fmt.Errorf("database password is required in production")
		}
	}

	// Validate log level
	validLogLevels := map[string]bool{
		"debug": true,
		"info":  true,
		"warn":  true,
		"error": true,
	}
	if !validLogLevels[c.Logging.Level] {
		return fmt.Errorf("invalid log level: %s", c.Logging.Level)
	}

	return nil
}

// IsDevelopment returns true if the application is running in development mode.
func (c *Config) IsDevelopment() bool {
	return c.App.Environment == "development"
}

// IsProduction returns true if the application is running in production mode.
func (c *Config) IsProduction() bool {
	return c.App.Environment == "production"
}

// GetDSN returns the database connection string based on the database type.
//
// Returns:
//   - string: database connection string
//   - error: nil on success, error if DSN cannot be constructed
func (c *Config) GetDSN() (string, error) {
	switch c.Database.Type {
	case "sqlite":
		return c.Database.Path, nil
	case "postgres":
		if c.Database.Password == "" {
			return "", fmt.Errorf("database password is required for PostgreSQL")
		}
		return fmt.Sprintf("host=%s port=%d user=%s password=%s dbname=%s sslmode=%s",
			c.Database.Host, c.Database.Port, c.Database.User,
			c.Database.Password, c.Database.Name, c.Database.SSLMode), nil
	case "mysql":
		if c.Database.Password == "" {
			return "", fmt.Errorf("database password is required for MySQL")
		}
		return fmt.Sprintf("%s:%s@tcp(%s:%d)/%s?charset=utf8mb4&parseTime=True&loc=Local",
			c.Database.User, c.Database.Password, c.Database.Host,
			c.Database.Port, c.Database.Name), nil
	default:
		return "", fmt.Errorf("unsupported database type: %s", c.Database.Type)
	}
}

// GetRedisAddr returns the Redis connection address.
// If URL is provided, it takes precedence over host:port.
func (c *Config) GetRedisAddr() string {
	if c.External.Redis.URL != "" {
		return c.External.Redis.URL
	}
	return fmt.Sprintf("%s:%d", c.External.Redis.Host, c.External.Redis.Port)
}

// Helper functions for environment variable parsing

// getEnv gets an environment variable or returns a default value.
func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

// getEnvAsInt gets an environment variable as integer or returns a default value.
func getEnvAsInt(key string, defaultValue int) int {
	if value := os.Getenv(key); value != "" {
		if intValue, err := strconv.Atoi(value); err == nil {
			return intValue
		}
	}
	return defaultValue
}

// getEnvAsBool gets an environment variable as boolean or returns a default value.
func getEnvAsBool(key string, defaultValue bool) bool {
	if value := os.Getenv(key); value != "" {
		if boolValue, err := strconv.ParseBool(value); err == nil {
			return boolValue
		}
	}
	return defaultValue
}

// getEnvAsDuration gets an environment variable as duration or returns a default value.
func getEnvAsDuration(key string, defaultValue time.Duration) time.Duration {
	if value := os.Getenv(key); value != "" {
		if duration, err := time.ParseDuration(value); err == nil {
			return duration
		}
	}
	return defaultValue
}

// getEnvAsSlice gets an environment variable as string slice or returns a default value.
func getEnvAsSlice(key string, defaultValue []string) []string {
	if value := os.Getenv(key); value != "" {
		return strings.Split(value, ",")
	}
	return defaultValue
}
