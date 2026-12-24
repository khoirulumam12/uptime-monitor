package main

import (
	"context"
	"crypto/subtle"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"strings"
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

	// Tangkap sinyal Ctrl+C (SIGINT) atau stop dari OS/Docker/PaaS (SIGTERM)
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	// Jalankan background checker dengan Goroutine yang bisa berhenti rapi
	checkerDone := make(chan struct{})
	go func() {
		defer close(checkerDone)
		monitor.Start(ctx)
	}()

	adminAPIKey := strings.TrimSpace(os.Getenv("ADMIN_API_KEY"))
	if adminAPIKey != "" {
		log.Println("[SECURITY] Proteksi admin aktif untuk endpoint mutasi (ADMIN_API_KEY diset)")
	} else {
		log.Println("[SECURITY] Proteksi admin nonaktif (set ADMIN_API_KEY sebelum deploy publik)")
	}

	r := gin.Default()
	_ = r.SetTrustedProxies(nil)
	r.Use(securityHeadersMiddleware())

	// Sajikan halaman Status Page di route utama
	r.StaticFile("/", "./templates/index.html")

	api := r.Group("/api")
	{
		// Health check asli dengan ping ke MySQL (timeout 2 detik)
		api.GET("/health", func(c *gin.Context) {
			pingCtx, cancel := context.WithTimeout(c.Request.Context(), 2*time.Second)
			defer cancel()

			if err := config.DB.PingContext(pingCtx); err != nil {
				log.Printf("[HEALTH] Database ping gagal: %v", err)
				c.JSON(http.StatusServiceUnavailable, gin.H{
					"status":   "error",
					"app":      "Uptime & API Monitor",
					"database": "disconnected",
				})
				return
			}

			c.JSON(http.StatusOK, gin.H{
				"status":       "ok",
				"app":          "Uptime & API Monitor",
				"database":     "connected",
				"auth_enabled": adminAPIKey != "",
			})
		})

		// Endpoint baca (publik / read-only Status Page)
		api.GET("/monitors", handlers.GetMonitors)
		api.GET("/monitors/:id/logs", handlers.GetMonitorLogs)

		// Endpoint mutasi & aksi manual (dilindungi jika ADMIN_API_KEY diset)
		admin := api.Group("")
		admin.Use(adminAuthMiddleware(adminAPIKey))
		{
			admin.POST("/monitors", handlers.CreateMonitor)
			admin.PUT("/monitors/:id", handlers.UpdateMonitor)
			admin.DELETE("/monitors/:id", handlers.DeleteMonitor)
			admin.POST("/monitors/:id/check", handlers.CheckMonitorNow)
		}
	}

	addr := resolveAddr()
	srv := &http.Server{
		Addr:              addr,
		Handler:           r,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       60 * time.Second,
		MaxHeaderBytes:    1 << 20, // 1 MB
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

	// Tunggu background checker selesai (dengan batas waktu agar container tidak hang)
	select {
	case <-checkerDone:
	case <-time.After(12 * time.Second):
		log.Println("Timeout menunggu background checker berhenti, melanjutkan shutdown...")
	}

	log.Println("Aplikasi selesai dihentikan.")
}

func resolveAddr() string {
	if port := strings.TrimSpace(os.Getenv("PORT")); port != "" {
		return ":" + strings.TrimPrefix(port, ":")
	}
	if envAddr := strings.TrimSpace(os.Getenv("APP_ADDR")); envAddr != "" {
		return envAddr
	}
	return "localhost:8080"
}

func securityHeadersMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Header("X-Content-Type-Options", "nosniff")
		c.Header("X-Frame-Options", "DENY")
		c.Header("Referrer-Policy", "strict-origin-when-cross-origin")
		c.Next()
	}
}

func adminAuthMiddleware(apiKey string) gin.HandlerFunc {
	expected := []byte(apiKey)

	return func(c *gin.Context) {
		if apiKey == "" {
			c.Next()
			return
		}

		token := strings.TrimSpace(c.GetHeader("X-API-Key"))
		if token == "" {
			authHeader := c.GetHeader("Authorization")
			if len(authHeader) > 7 && strings.EqualFold(authHeader[:7], "Bearer ") {
				token = strings.TrimSpace(authHeader[7:])
			}
		}

		if subtle.ConstantTimeCompare([]byte(token), expected) != 1 {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
				"error": "akses ditolak: API key admin tidak valid atau belum dikirim",
			})
			return
		}

		c.Next()
	}
}
