package config

import (
	"crypto/tls"
	"crypto/x509"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/go-sql-driver/mysql"
	"github.com/joho/godotenv"
)

type Config struct {
	AppEnv          string
	AppPort         string
	DBHost          string
	DBPort          string
	DBUser          string
	DBPassword      string
	DBName          string
	DBTLS           string // "", "false", "true", "skip-verify", or "custom" (when DB_CA_CERT is set)
	DBCaCert        string
	JWTSecret       string
	JWTExpiresHours time.Duration
	CORSOrigins     string
}

func Load() (*Config, error) {
	_ = godotenv.Load()

	expHours := 24
	if raw := os.Getenv("JWT_EXPIRES_HOURS"); raw != "" {
		if parsed, err := strconv.Atoi(raw); err == nil && parsed > 0 {
			expHours = parsed
		}
	}

	appPort := os.Getenv("APP_PORT")
	if appPort == "" {
		appPort = os.Getenv("PORT") // Koyeb injects PORT automatically
	}
	if appPort == "" {
		appPort = "8080"
	}

	cfg := &Config{
		AppEnv:          getEnv("APP_ENV", "development"),
		AppPort:         appPort,
		DBHost:          getEnv("DB_HOST", "127.0.0.1"),
		DBPort:          getEnv("DB_PORT", "3306"),
		DBUser:          getEnv("DB_USER", "root"),
		DBPassword:      os.Getenv("DB_PASSWORD"),
		DBName:          getEnv("DB_NAME", "hitung_gizi"),
		DBTLS:           strings.TrimSpace(strings.ToLower(os.Getenv("DB_TLS"))),
		DBCaCert:        os.Getenv("DB_CA_CERT"),
		JWTSecret:       getEnv("JWT_SECRET", "dev-insecure-secret-change-me-32chars"),
		JWTExpiresHours: time.Duration(expHours) * time.Hour,
		CORSOrigins:     getEnv("CORS_ORIGINS", "*"),
	}

	if cfg.AppEnv == "production" && len(cfg.JWTSecret) < 32 {
		return nil, fmt.Errorf("JWT_SECRET must be at least 32 characters in production")
	}

	if err := cfg.registerMySQLTLS(); err != nil {
		return nil, err
	}

	return cfg, nil
}

func (c *Config) registerMySQLTLS() error {
	if strings.TrimSpace(c.DBCaCert) == "" {
		return nil
	}
	// Support literal "\n" escapes when pasted as a single-line env var on Koyeb
	pemStr := strings.ReplaceAll(c.DBCaCert, `\n`, "\n")
	rootPool := x509.NewCertPool()
	if !rootPool.AppendCertsFromPEM([]byte(pemStr)) {
		return fmt.Errorf("invalid DB_CA_CERT PEM data")
	}
	if err := mysql.RegisterTLSConfig("aiven-ca", &tls.Config{
		RootCAs: rootPool,
	}); err != nil {
		return fmt.Errorf("register mysql tls config: %w", err)
	}
	c.DBTLS = "aiven-ca"
	return nil
}

func (c *Config) DSN() string {
	dsn := fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?parseTime=true&charset=utf8mb4&loc=Local",
		c.DBUser, c.DBPassword, c.DBHost, c.DBPort, c.DBName)

	switch c.DBTLS {
	case "", "false", "0":
		return dsn
	default:
		return dsn + "&tls=" + c.DBTLS
	}
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
