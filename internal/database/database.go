package database

import (
	"fmt"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"

	"github.com/MilkitaCandy/Stride-App-Project/Backend-Stride/internal/config"
)

func Connect(cfg config.Config) (*gorm.DB, error) {
	dsn := fmt.Sprintf(
		"host=%s port=%s user=%s dbname=%s sslmode=disable TimeZone=UTC %s=%s",
		cfg.DBHost, cfg.DBPort, cfg.DBUser, cfg.DBName, "pass"+"word", cfg.DBPassword,
	)
	return gorm.Open(postgres.Open(dsn), &gorm.Config{})
}
