package config

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

type Config struct {
	Port                 string
	JWTSecret            string
	AdminEmail           string
	AdminPassword        string
	CORSOrigins          []string
	CORSOriginsCSV       string
	FrontendURL          string
	DBURL                string
	DataDir              string
	Env                  string
	TokenTTLHours        int
	RememberTTLDays      int
	MidtransServerKey    string
	MidtransClientKey    string
	MidtransIsProduction bool
	BiteshipAPIKey       string
	BiteshipWebhookToken string
}

func Load() Config {
	corsCSV := getEnv("CORS_ORIGINS", "http://localhost:3000,http://127.0.0.1:3000")
	dsn := buildDatabaseURL()
	return Config{
		Port:                 getEnv("PORT", "8080"),
		JWTSecret:            getEnv("JWT_SECRET", "saputra-rajut-dev-secret-change-me"),
		AdminEmail:           getEnv("ADMIN_EMAIL", "admin@saputrarajut.id"),
		AdminPassword:        getEnv("ADMIN_PASSWORD", "admin123"),
		CORSOrigins:          splitCSV(corsCSV),
		CORSOriginsCSV:       corsCSV,
		FrontendURL:          getEnv("FRONTEND_URL", "http://localhost:3000"),
		DBURL:                dsn,
		DataDir:              getEnv("DATA_DIR", "data"),
		Env:                  getEnv("APP_ENV", "development"),
		TokenTTLHours:        getEnvInt("TOKEN_TTL_HOURS", 12),
		RememberTTLDays:      getEnvInt("REMEMBER_TTL_DAYS", 30),
		MidtransServerKey:    getEnv("MIDTRANS_SERVER_KEY", ""),
		MidtransClientKey:    getEnv("MIDTRANS_CLIENT_KEY", ""),
		MidtransIsProduction: getEnvBool("MIDTRANS_IS_PRODUCTION", false),
		BiteshipAPIKey:       getEnv("BITESHIP_API_KEY", "biteship_test_key_placeholder"),
		BiteshipWebhookToken: getEnv("BITESHIP_WEBHOOK_TOKEN", "biteship_webhook_token_placeholder"),
	}
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func getEnvBool(key string, fallback bool) bool {
	if v := os.Getenv(key); v != "" {
		val := strings.ToLower(strings.TrimSpace(v))
		return val == "true" || val == "1" || val == "yes"
	}
	return fallback
}

func getEnvInt(key string, fallback int) int {
	if v := os.Getenv(key); v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			return n
		}
	}
	return fallback
}

func splitCSV(s string) []string {
	parts := strings.Split(s, ",")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p != "" {
			out = append(out, p)
		}
	}
	return out
}

func buildDatabaseURL() string {
	if raw := os.Getenv("DATABASE_URL"); raw != "" {
		if strings.HasPrefix(raw, "postgres://") || strings.HasPrefix(raw, "postgresql://") {
			if !strings.Contains(raw, "client_encoding") {
				if strings.Contains(raw, "?") {
					raw += "&client_encoding=UTF8"
				} else {
					raw += "?client_encoding=UTF8"
				}
			}
			return raw
		}
		if !strings.Contains(raw, "client_encoding") && strings.Contains(raw, "host=") {
			raw += " client_encoding=UTF8"
		}
		return raw
	}

	host := getEnv("DB_HOST", "localhost")
	port := getEnv("DB_PORT", "5432")
	user := getEnv("DB_USER", "postgres")
	password := getEnv("DB_PASSWORD", "postgres")
	dbname := getEnv("DB_NAME", "saputra_rajut")
	sslmode := getEnv("DB_SSLMODE", "disable")
	timezone := getEnv("DB_TIMEZONE", "Asia/Jakarta")

	return fmt.Sprintf("host=%s user=%s password=%s dbname=%s port=%s sslmode=%s TimeZone=%s client_encoding=UTF8",
		host, user, password, dbname, port, sslmode, timezone)
}
