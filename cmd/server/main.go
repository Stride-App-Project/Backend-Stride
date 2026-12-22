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
	if err := db.AutoMigrate(
		&model.User{},
		&model.Activity{},
		&model.Follow{},
		&model.Like{},
		&model.Comment{},
		&model.Notification{},
		&model.Post{},
		&model.PostImage{},
		&model.PostLike{},
		&model.PostComment{},
	); err != nil {
		log.Fatal("gagal migrate: ", err)
	}

	// Folder penyimpanan gambar (dibuat kalau belum ada).
	imageService, err := service.NewImageService(cfg.UploadDir)
	if err != nil {
		log.Fatal("gagal menyiapkan folder upload: ", err)
	}

	// Rakit semua lapisan: repository -> service -> handler -> router.
	userRepo := repository.NewUserRepository(db)
	activityRepo := repository.NewActivityRepository(db)
	followRepo := repository.NewFollowRepository(db)
	likeRepo := repository.NewLikeRepository(db)
	commentRepo := repository.NewCommentRepository(db)
	leaderboardRepo := repository.NewLeaderboardRepository(db)
	notificationRepo := repository.NewNotificationRepository(db)
	postRepo := repository.NewPostRepository(db)
	postLikeRepo := repository.NewPostLikeRepository(db)
	postCommentRepo := repository.NewPostCommentRepository(db)
	feedRepo := repository.NewFeedRepository(db)

	authService := service.NewAuthService(userRepo, cfg.JWTSecret, time.Duration(cfg.JWTExpireHours)*time.Hour)
	notificationService := service.NewNotificationService(notificationRepo, userRepo, activityRepo, postRepo)
	activityService := service.NewActivityService(activityRepo, userRepo, followRepo, likeRepo, commentRepo)
	profileService := service.NewProfileService(userRepo, activityRepo)
	statsService := service.NewStatsService(userRepo, activityRepo)
	socialService := service.NewSocialService(userRepo, followRepo, notificationService)
	engagementService := service.NewEngagementService(activityService, activityRepo, userRepo, followRepo, likeRepo, commentRepo, notificationService)
	leaderboardService := service.NewLeaderboardService(leaderboardRepo)
	postService := service.NewPostService(postRepo, userRepo, followRepo, imageService, postLikeRepo, postCommentRepo)
	postEngagementService := service.NewPostEngagementService(postService, postRepo, userRepo, followRepo, postLikeRepo, postCommentRepo, notificationService)
	feedService := service.NewFeedService(feedRepo, postRepo, userRepo, activityService, postService)

	authHandler := handler.NewAuthHandler(authService)
	userHandler := handler.NewUserHandler(profileService, imageService, cfg.PublicBaseURL)
	activityHandler := handler.NewActivityHandler(activityService)
	statsHandler := handler.NewStatsHandler(statsService)
	socialHandler := handler.NewSocialHandler(socialService)
	engagementHandler := handler.NewEngagementHandler(engagementService)
	leaderboardHandler := handler.NewLeaderboardHandler(leaderboardService)
	notificationHandler := handler.NewNotificationHandler(notificationService)
	postHandler := handler.NewPostHandler(postService)
	postEngagementHandler := handler.NewPostEngagementHandler(postEngagementService)
	mediaHandler := handler.NewMediaHandler(imageService)
	feedHandler := handler.NewFeedHandler(feedService)

	r := router.Setup(authHandler, userHandler, activityHandler, statsHandler, socialHandler, engagementHandler, leaderboardHandler, notificationHandler, postHandler, postEngagementHandler, mediaHandler, feedHandler, authService)
	if err := r.Run(":" + cfg.Port); err != nil {
		log.Fatal(err)
	}
}
