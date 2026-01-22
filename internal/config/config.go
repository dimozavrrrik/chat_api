package main

import (
	"fmt"
	"strconv"
)

type Config struct {
	DBHost     string
	DBPort     string
	DBUser     string
	DBPassword string
	DBName     string
	DBSSLMode  string
	Port       string
}

// Загружает конфигурацию из переменных окружения (пока просто константы в коде сделал)
func Load() (*Config, error) {
	cfg := &Config{
		DBHost:     "localhost",
		DBPort:     "5432",
		DBUser:     "postgres",
		DBPassword: "postgres",
		DBName:     "api_chat",
		DBSSLMode:  "disable",
		Port:       "8080",
	}
	return cfg, nil
}

// Возвращаем строку подключения
func (c *Config) DNS() string {
	return fmt.Sprintf("host= %s, port= %s, user = %s, password = %s, dbname = %s, sslmode = %s", c.DBHost, c.DBPort, c.DBUser, c.DBPassword, c.DBName, c.DBSSLMode)
}

// Получаем порт числом
func (c *Config) GetPort() int {
	port, err := strconv.Atoi(c.Port)
	if err != nil {
		return 8080
	}
	return port
}
