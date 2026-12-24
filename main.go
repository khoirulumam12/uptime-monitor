package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
	"uptime-monitor/config"
	"uptime-monitor/handlers"
	"uptime-monitor/monitor"

	"github.com/gin-gonic/gin"
)

func main() {
	config.ConnectDB()
	defer func() {
		if err := config.DB.Close(); err != nil {
			log.Printf("Gagal menutup koneksi database: %v", err)
		} else {
			log.Println("Koneksi database ditutup dengan rapi")
		}
	}()

	// Tangkap sinyal Ctrl+C (SIGINT) atau stop dari OS/Docker (SIGTERM)
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	// Jalankan background checker dengan Goroutine yang bisa berhenti rapi
	checkerDone := make(chan struct{})
	go func() {
		defer close(checkerDone)
		monitor.Start(ctx)
	}()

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

	addr := os.Getenv("APP_ADDR")
	if addr == "" {
		addr = "localhost:8080"
	}

	srv := &http.Server{
		Addr:    addr,
		Handler: r,
	}

	// Jalankan HTTP server di Goroutine terpisah agar main bisa menunggu sinyal shutdown
	go func() {
		log.Printf("Server berjalan di %s (tekan Ctrl+C untuk berhenti)", addr)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("Gagal menjalankan server: %v", err)
		}
	}()

	// Tunggu sinyal berhenti
	<-ctx.Done()
	stop() // Jika Ctrl+C ditekan lagi, kembalikan ke perilaku force stop bawaan OS
	log.Println("Sinyal shutdown diterima, menghentikan server...")

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := srv.Shutdown(shutdownCtx); err != nil {
		log.Printf("Server berhenti paksa: %v", err)
	} else {
		log.Println("Server HTTP berhenti dengan rapi")
	}

	// Tunggu background checker selesai sebelum defer menutup koneksi database
	<-checkerDone
	log.Println("Aplikasi selesai dihentikan.")
}
