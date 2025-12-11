package config

import (
	"log"
	"os"
)

// Config holds application configuration values
type Config struct {
	Port         string
	DBHost       string
	DBPort       string
	DBUser       string
	DBPassword   string
	DBName       string
}

func LoadConfig() *Config {
	port := os.Getenv("PORT")
	if port == "" {
		port = ":3000"
	}

	dbHost := os.Getenv("DB_HOST")
	if dbHost == "" {
		dbHost = "localhost"
	}

	dbPort := os.Getenv("DB_PORT")
	if dbPort == "" {
		dbPort = "3306"
	}

	dbUser := os.Getenv("DB_USER")
	if dbUser == "" {
		dbUser = "root"
	}

	dbPassword := os.Getenv("DB_PASSWORD")
	if dbPassword == "" {
		dbPassword = "abcd1234"
	}

	dbName := os.Getenv("DB_NAME")
	if dbName == "" {
		dbName = "hostedhnt"
	}

	return &Config{
		Port:       port,
		DBHost:     dbHost,
		DBPort:     dbPort,
		DBUser:     dbUser,
		DBPassword: dbPassword,
		DBName:     dbName,
	}
}

func (c *Config) Print() {
	log.Printf("Port: %s, DBHost: %s, DBPort: %s, DBUser: %s, DBName: %s",
		c.Port, c.DBHost, c.DBPort, c.DBUser, c.DBName)
}
