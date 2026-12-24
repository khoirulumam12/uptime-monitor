package main

import (
	"net/http"
	"uptime-monitor/config"
	"uptime-monitor/handlers"
	"uptime-monitor/monitor"

	"github.com/gin-gonic/gin"
)

func main() {
	config.ConnectDB()

	// Jalankan background checker dengan Goroutine (tidak memblokir server web)
	go monitor.Start()

	r := gin.Default()
	_ = r.SetTrustedProxies(nil)

	// Sajikan halaman Status Page di route utama
	r.StaticFile("/", "./templates/index.html")

	api := r.Group("/api")
	{
		api.GET("/health", func(c *gin.Context) {
			c.JSON(http.StatusOK, gin.H{
				"status":   "ok",
				"app":      "Uptime & API Monitor",
				"database": "connected",
			})
		})

		api.GET("/monitors", handlers.GetMonitors)
		api.POST("/monitors", handlers.CreateMonitor)
		api.PUT("/monitors/:id", handlers.UpdateMonitor)
		api.DELETE("/monitors/:id", handlers.DeleteMonitor)
		api.GET("/monitors/:id/logs", handlers.GetMonitorLogs)
		api.POST("/monitors/:id/check", handlers.CheckMonitorNow)
	}

	if err := r.Run("localhost:8080"); err != nil {
		panic(err)
	}
}
