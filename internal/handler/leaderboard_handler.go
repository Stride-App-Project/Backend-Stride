package handler

import (
	"errors"
	"log"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	"github.com/MilkitaCandy/Stride-App-Project/Backend-Stride/internal/middleware"
	"github.com/MilkitaCandy/Stride-App-Project/Backend-Stride/internal/service"
)

type LeaderboardHandler struct {
	leaderboard *service.LeaderboardService
}

func NewLeaderboardHandler(leaderboard *service.LeaderboardService) *LeaderboardHandler {
	return &LeaderboardHandler{leaderboard: leaderboard}
}

// GET /leaderboard?period=week|month&metric=distance|duration|count&type=run|walk|cycle&date=YYYY-MM-DD&tz=Asia/Jakarta&limit=50
// Semua parameter opsional: default minggu ini, urut berdasarkan jarak, semua jenis aktivitas.
func (h *LeaderboardHandler) Get(c *gin.Context) {
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "50"))
	if limit < 1 || limit > 100 {
		limit = 50
	}

	viewerID := c.GetUint(middleware.UserIDKey)
	res, err := h.leaderboard.Leaderboard(
		viewerID,
		c.Query("period"),
		c.Query("date"),
		c.Query("tz"),
		c.Query("metric"),
		c.Query("type"),
		limit,
	)
	if err != nil {
		switch {
		case errors.Is(err, service.ErrInvalidPeriod),
			errors.Is(err, service.ErrInvalidDate),
			errors.Is(err, service.ErrInvalidTimezone),
			errors.Is(err, service.ErrInvalidMetric),
			errors.Is(err, service.ErrInvalidType):
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		default:
			log.Println("ambil leaderboard gagal:", err)
			c.JSON(http.StatusInternalServerError, gin.H{"error": "terjadi kesalahan server"})
		}
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": res})
}
