package main

import (
	"cti-platform/config"
	"cti-platform/handlers"

	"github.com/gin-gonic/gin"
)

func main() {

	config.ConnectDatabase()

	router := gin.Default()

	router.GET("/incidents", handlers.GetIncidents)
	router.POST("/incidents", handlers.CreateIncident)
	router.GET("/dashboard/summary", handlers.DashboardSummary)
	router.GET("/dashboard/:field", handlers.GetDashboardStats)
	router.Run(":8080")
}
