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
	engagementHandler *handler.EngagementHandler,
	leaderboardHandler *handler.LeaderboardHandler,
	notificationHandler *handler.NotificationHandler,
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

		// Suka dan komentar
		protected.POST("/activities/:id/like", engagementHandler.Like)
		protected.DELETE("/activities/:id/like", engagementHandler.Unlike)
		protected.GET("/activities/:id/likes", engagementHandler.Likers)
		protected.POST("/activities/:id/comments", engagementHandler.AddComment)
		protected.GET("/activities/:id/comments", engagementHandler.Comments)
		protected.DELETE("/comments/:id", engagementHandler.DeleteComment)

		protected.GET("/feed", activityHandler.Feed)
		protected.GET("/leaderboard", leaderboardHandler.Get)

		// Notifikasi
		protected.GET("/notifications", notificationHandler.List)
		protected.GET("/notifications/unread-count", notificationHandler.UnreadCount)
		protected.POST("/notifications/read", notificationHandler.Read)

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
