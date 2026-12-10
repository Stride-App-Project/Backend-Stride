package main

import (
	"log"
	"time"

	"github.com/MilkitaCandy/Stride-App-Project/Backend-Stride/internal/config"
	"github.com/MilkitaCandy/Stride-App-Project/Backend-Stride/internal/database"
	"github.com/MilkitaCandy/Stride-App-Project/Backend-Stride/internal/handler"
	"github.com/MilkitaCandy/Stride-App-Project/Backend-Stride/internal/model"
	"github.com/MilkitaCandy/Stride-App-Project/Backend-Stride/internal/repository"
	"github.com/MilkitaCandy/Stride-App-Project/Backend-Stride/internal/router"
	"github.com/MilkitaCandy/Stride-App-Project/Backend-Stride/internal/service"
)

func main() {
	cfg := config.Load()
	if cfg.JWTSecret == "" {
		log.Fatal("JWT_SECRET belum diisi di file .env")
	}

	db, err := database.Connect(cfg)
	if err != nil {
		log.Fatal("gagal konek database: ", err)
	}
	log.Println("berhasil konek database")

	// Buat/update tabel otomatis dari struct model.
	if err := db.AutoMigrate(&model.User{}, &model.Activity{}, &model.Follow{}); err != nil {
		log.Fatal("gagal migrate: ", err)
	}

	// Rakit semua lapisan: repository -> service -> handler -> router.
	userRepo := repository.NewUserRepository(db)
	activityRepo := repository.NewActivityRepository(db)
	followRepo := repository.NewFollowRepository(db)

	authService := service.NewAuthService(userRepo, cfg.JWTSecret, time.Duration(cfg.JWTExpireHours)*time.Hour)
	activityService := service.NewActivityService(activityRepo, userRepo, followRepo)
	profileService := service.NewProfileService(userRepo, activityRepo)
	statsService := service.NewStatsService(userRepo, activityRepo)
	socialService := service.NewSocialService(userRepo, followRepo)

	authHandler := handler.NewAuthHandler(authService)
	userHandler := handler.NewUserHandler(profileService)
	activityHandler := handler.NewActivityHandler(activityService)
	statsHandler := handler.NewStatsHandler(statsService)
	socialHandler := handler.NewSocialHandler(socialService)

	r := router.Setup(authHandler, userHandler, activityHandler, statsHandler, socialHandler, authService)
	if err := r.Run(":" + cfg.Port); err != nil {
		log.Fatal(err)
	}
}
