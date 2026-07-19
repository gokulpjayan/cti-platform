package handlers

import (
	"net/http"
	"strconv"

	"cti-platform/models"
	"cti-platform/services"

	"github.com/gin-gonic/gin"
)

// =======================
// Get All Incidents
// =======================

func GetIncidents(c *gin.Context) {

	// Filters
	title := c.Query("title")
	category := c.Query("category")
	country := c.Query("country")
	source := c.Query("source")

	// Pagination
	pageStr := c.DefaultQuery("page", "1")
	limitStr := c.DefaultQuery("limit", "10")

	page, err := strconv.Atoi(pageStr)
	if err != nil || page < 1 {
		page = 1
	}

	limit, err := strconv.Atoi(limitStr)
	if err != nil || limit < 1 {
		limit = 10
	}

	incidents, err := services.GetIncidents(
		title,
		category,
		country,
		source,
		page,
		limit,
	)

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, incidents)
}

// =======================
// Create Incident
// =======================

func CreateIncident(c *gin.Context) {

	var incident models.Incident

	if err := c.ShouldBindJSON(&incident); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid request body",
		})
		return
	}

	err := services.CreateIncident(incident)

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": err.Error(),
		})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"message": "Incident created successfully",
	})
}

// =======================
// Dashboard Summary
// =======================

func DashboardSummary(c *gin.Context) {

	summary, err := services.GetDashboardSummary()

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, summary)
}

// =======================
// Generic Dashboard Stats
// =======================

func GetDashboardStats(c *gin.Context) {

	field := c.Param("field")

	stats, err := services.GetGroupedStats(field)

	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, stats)
}
