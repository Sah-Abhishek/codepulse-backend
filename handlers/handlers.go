package handlers

import (
	"log"
	"net/http"
	"strconv"
	"time"

	"codepulse-backend/models"
	"codepulse-backend/services"

	"github.com/gin-gonic/gin"
)

type Handler struct {
	session *services.SessionService
	stats   *services.StatsService
}

func New(session *services.SessionService, stats *services.StatsService) *Handler {
	return &Handler{session: session, stats: stats}
}

func (h *Handler) Heartbeat(c *gin.Context) {
	var req models.HeartbeatRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error ": err.Error()})
		return
	}

	hb := models.Heartbeat{
		Extension: req.Extension,
		Filename:  req.Filename,
		Project:   req.Project,
		Timestamp: req.Timestamp,
	}

	if hb.Timestamp == 0 {
		hb.Timestamp = time.Now().Unix()
	}

	if err := h.session.ProcessHeartbeat(hb); err != nil {
		log.Printf("Error heartbeat: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to proceed"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"status": "ok"})
}

func (h *Handler) BatchHeartbeat(c *gin.Context) {
	var batch []models.HeartbeatRequest
	if err := c.ShouldBindJSON(&batch); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if len(batch) == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "empty batch"})
		return
	}

	if len(batch) > 1000 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "max 1000 per batch"})
		return
	}

	var failed int
	for _, req := range batch {
		hb := models.Heartbeat{
			Extension: req.Extension,
			Filename:  req.Filename,
			Project:   req.Project,
			Timestamp: req.Timestamp,
		}

		if hb.Timestamp == 0 {
			hb.Timestamp = time.Now().Unix()
		}

		if err := h.session.ProcessHeartbeat(hb); err != nil {
			log.Printf("Error batch: %v", err)
			failed++
		}
	}

	c.JSON(http.StatusOK, gin.H{
		"status":   "ok",
		"recieved": len(batch),
		"failed":   failed,
	})
}

// GET /api/today

func (h *Handler) Today(c *gin.Context) {
	stats, total, err := h.stats.Today()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to fetch"})
		return
	}

	if stats == nil {
		stats = []models.LanguageStat{}
	}

	c.JSON(http.StatusOK, gin.H{
		"date":           time.Now().UTC().Format("2006-01-02"),
		"stats":          stats,
		"total_seconds":  total,
		"total_readable": models.FormatDuration(total),
	})
}

// GET /api/stats?days=14

func (h *Handler) Stats(c *gin.Context) {
	days := 14
	if d := c.Query("days"); d != "" {
		if v, err := strconv.Atoi(d); err == nil && v > 0 && v <= 365 {
			days = v
		}
	}

	daily, err := h.stats.Daily(days)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to fetch"})
		return
	}

	if daily == nil {
		daily = []models.DailyStat{}
	}

	c.JSON(http.StatusOK, gin.H{"days": days, "data": daily})
}

// GET /api/project?days=30

func (h *Handler) Projects(c *gin.Context) {
	days := 30
	if d := c.Query("days"); d != "" {
		if v, err := strconv.Atoi(d); err == nil && v > 0 && v <= 365 {
			days = v
		}
	}

	projects, err := h.stats.Projects(days)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to fetch"})
		return
	}

	if projects == nil {
		projects = []models.ProjectStat{}
	}
	c.JSON(http.StatusOK, gin.H{"days": days, "projects": projects})
}

// GET /api/weekly

func (h *Handler) Weekly(c *gin.Context) {
	report, err := h.stats.Weekly()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to generate"})
		return
	}
	c.JSON(http.StatusOK, report)
}

// POST /api/rebuild

func (h *Handler) Rebuild(c *gin.Context) {
	if err := h.session.RebuildAll(); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"status": "rebuilt"})
}
