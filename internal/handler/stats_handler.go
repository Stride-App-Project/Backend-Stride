package handler

import (
	"errors"
	"log"
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/MilkitaCandy/Stride-App-Project/Backend-Stride/internal/middleware"
	"github.com/MilkitaCandy/Stride-App-Project/Backend-Stride/internal/service"
)

type StatsHandler struct {
	stats *service.StatsService
}

func NewStatsHandler(stats *service.StatsService) *StatsHandler {
	return &StatsHandler{stats: stats}
}

// GET /stats/summary?period=week|month&date=YYYY-MM-DD&tz=Asia/Jakarta
// Semua parameter opsional: default minggu ini, zona waktu Asia/Jakarta.
func (h *StatsHandler) Summary(c *gin.Context) {
	userID := c.GetUint(middleware.UserIDKey)

	res, err := h.stats.Summary(
		userID,
		c.Query("period"),
		c.Query("date"),
		c.Query("tz"),
	)
	if err != nil {
		switch {
		case errors.Is(err, service.ErrInvalidPeriod),
			errors.Is(err, service.ErrInvalidDate),
			errors.Is(err, service.ErrInvalidTimezone):
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		case errors.Is(err, service.ErrUserNotFound):
			c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		default:
			log.Println("ambil ringkasan gagal:", err)
			c.JSON(http.StatusInternalServerError, gin.H{"error": "terjadi kesalahan server"})
		}
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": res})
}
