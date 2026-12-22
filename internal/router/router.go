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
	postHandler *handler.PostHandler,
	postEngagementHandler *handler.PostEngagementHandler,
	mediaHandler *handler.MediaHandler,
	feedHandler *handler.FeedHandler,
	authService *service.AuthService,
) *gin.Engine {
	r := gin.Default()

	r.GET("/ping", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"message": "pong"})
	})

	// Gambar (tanpa login, nama file acak)
	r.GET("/media/:name", mediaHandler.Serve)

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
		protected.POST("/me/photo", userHandler.UploadPhoto)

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

		// Post gambar
		protected.POST("/posts", postHandler.Create)
		protected.GET("/posts/:id", postHandler.Get)
		protected.DELETE("/posts/:id", postHandler.Delete)

		// Suka dan komentar untuk post foto
		protected.POST("/posts/:id/like", postEngagementHandler.Like)
		protected.DELETE("/posts/:id/like", postEngagementHandler.Unlike)
		protected.GET("/posts/:id/likes", postEngagementHandler.Likers)
		protected.POST("/posts/:id/comments", postEngagementHandler.AddComment)
		protected.GET("/posts/:id/comments", postEngagementHandler.Comments)
		protected.DELETE("/posts/:id/comments/:commentId", postEngagementHandler.DeleteComment)

		protected.GET("/feed", feedHandler.Get) // aktivitas dan post tercampur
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
		protected.GET("/users/:id/posts", postHandler.UserPosts)
	}

	return r
}
