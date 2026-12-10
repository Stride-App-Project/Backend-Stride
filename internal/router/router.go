package router

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/MilkitaCandy/Stride-App-Project/Backend-Stride/internal/handler"
	"github.com/MilkitaCandy/Stride-App-Project/Backend-Stride/internal/middleware"
	"github.com/MilkitaCandy/Stride-App-Project/Backend-Stride/internal/service"
)

// Daftar semua alamat (endpoint) API ada di sini.
func Setup(
	authHandler *handler.AuthHandler,
	userHandler *handler.UserHandler,
	activityHandler *handler.ActivityHandler,
	statsHandler *handler.StatsHandler,
	socialHandler *handler.SocialHandler,
	authService *service.AuthService,
) *gin.Engine {
	r := gin.Default()

	r.GET("/ping", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"message": "pong"})
	})

	// Tanpa login
	auth := r.Group("/auth")
	{
		auth.POST("/register", authHandler.Register)
		auth.POST("/login", authHandler.Login)
	}

	// Wajib login (ada token)
	protected := r.Group("/")
	protected.Use(middleware.Auth(authService))
	{
		protected.GET("/me", userHandler.GetMe)
		protected.PUT("/me", userHandler.UpdateMe)

		protected.POST("/activities", activityHandler.Create)
		protected.GET("/activities", activityHandler.List)
		protected.GET("/activities/:id", activityHandler.GetByID)
		protected.PUT("/activities/:id", activityHandler.Update)
		protected.DELETE("/activities/:id", activityHandler.Delete)

		protected.GET("/feed", activityHandler.Feed)

		protected.GET("/stats/summary", statsHandler.Summary)

		// Sosial: cari teman, profil publik, follow/unfollow
		protected.GET("/users", socialHandler.Search)
		protected.GET("/users/:id", socialHandler.Profile)
		protected.POST("/users/:id/follow", socialHandler.Follow)
		protected.DELETE("/users/:id/follow", socialHandler.Unfollow)
		protected.GET("/users/:id/followers", socialHandler.Followers)
		protected.GET("/users/:id/following", socialHandler.Following)
		protected.GET("/users/:id/activities", activityHandler.UserActivities)
	}

	return r
}
