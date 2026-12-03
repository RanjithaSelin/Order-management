package config

import (
	"fmt"
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	GatewayPort       string // <--- ADD THIS FIELD
	OrderServicePort  string
	ProductServiceURL string
	DBHost            string
	DBPort            string
	DBUser            string
	DBPassword        string
	DBName            string
}

func Load() Config {
	_ = godotenv.Load()

	return Config{
		GatewayPort:       getEnv("GATEWAY_PORT", "8080"), // <--- MAP GATEWAY PORT
		OrderServicePort:  getEnv("ORDER_SERVICE_PORT", "8081"),
		ProductServiceURL: getEnv("PRODUCT_SERVICE_URL", "http://localhost:8082"),
		DBHost:            getEnv("DB_HOST", "localhost"),
		DBPort:            getEnv("DB_PORT", "5432"),
		DBUser:            getEnv("DB_USER", "postgres"),
		DBPassword:        getEnv("DB_PASSWORD", "postgres"),
		DBName:            getEnv("DB_NAME", "order_product"),
	}
}

func (c Config) DSN() string {
	return fmt.Sprintf("host=%s user=%s password=%s dbname=%s port=%s sslmode=disable",
		c.DBHost, c.DBUser, c.DBPassword, c.DBName, c.DBPort)
}

func getEnv(key, fallback string) string {
	if val := os.Getenv(key); val != "" {
		return val
	}
	return fallback
}