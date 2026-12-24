package handlers

import (
	"database/sql"
	"math"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"uptime-monitor/config"
	"uptime-monitor/models"
	"uptime-monitor/monitor"

	"github.com/gin-gonic/gin"
)

func parseID(c *gin.Context) (int, bool) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil || id <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "ID monitor tidak valid"})
		return 0, false
	}
	return id, true
}

func isValidHTTPURL(raw string) bool {
	u, err := url.ParseRequestURI(raw)
	if err != nil {
		return false
	}
	return (u.Scheme == "http" || u.Scheme == "https") && u.Host != ""
}

// GET /api/monitors
func GetMonitors(c *gin.Context) {
	query := `
		SELECT
			m.id, m.nama, m.url, m.interval_detik, m.is_active,
			m.status_terakhir, m.http_code, m.response_time_ms,
			m.last_checked_at, m.created_at,
			COALESCE(
				(SELECT ROUND(
					SUM(CASE WHEN l.status = 'UP' THEN 1 ELSE 0 END) * 100.0 / NULLIF(COUNT(*), 0),
					2
				)
				FROM check_logs l WHERE l.monitor_id = m.id),
				0
			) AS uptime_persen
		FROM monitors m
		ORDER BY m.id ASC
	`

	rows, err := config.DB.Query(query)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal mengambil data monitor"})
		return
	}
	defer rows.Close()

	list := []models.Monitor{}
	var up, down, pending, paused int
	var totalRespMs, upRespCount int
	var totalUptime float64
	var checkedCount int

	for rows.Next() {
		var m models.Monitor
		err := rows.Scan(
			&m.ID, &m.Nama, &m.URL, &m.IntervalDetik, &m.IsActive,
			&m.StatusTerakhir, &m.HTTPCode, &m.ResponseTimeMs,
			&m.LastCheckedAt, &m.CreatedAt, &m.UptimePersen,
		)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal membaca data monitor"})
			return
		}

		if !m.IsActive {
			paused++
		} else {
			switch m.StatusTerakhir {
			case "UP":
				up++
				totalRespMs += m.ResponseTimeMs
				upRespCount++
			case "DOWN":
				down++
			default:
				pending++
			}
		}

		if m.LastCheckedAt != nil {
			totalUptime += m.UptimePersen
			checkedCount++
		}

		list = append(list, m)
	}

	avgRespMs := 0
	if upRespCount > 0 {
		avgRespMs = totalRespMs / upRespCount
	}

	avgUptime := 0.0
	if checkedCount > 0 {
		avgUptime = math.Round((totalUptime/float64(checkedCount))*100) / 100
	}

	c.JSON(http.StatusOK, gin.H{
		"summary": gin.H{
			"total":           len(list),
			"up":              up,
			"down":            down,
			"pending":         pending,
			"paused":          paused,
			"avg_response_ms": avgRespMs,
			"avg_uptime":      avgUptime,
		},
		"data": list,
	})
}

// POST /api/monitors
func CreateMonitor(c *gin.Context) {
	var req models.CreateMonitorRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Input tidak valid: pastikan nama, URL lengkap (http/https), dan interval (10-3600 detik) benar"})
		return
	}

	req.Nama = strings.TrimSpace(req.Nama)
	req.URL = strings.TrimSpace(req.URL)
	if !isValidHTTPURL(req.URL) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "URL harus diawali http:// atau https://"})
		return
	}

	res, err := config.DB.Exec(
		"INSERT INTO monitors (nama, url, interval_detik) VALUES (?, ?, ?)",
		req.Nama, req.URL, req.IntervalDetik,
	)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal menyimpan monitor"})
		return
	}

	idBaru, _ := res.LastInsertId()

	// Cek pertama kali secara asinkron agar respons POST tetap cepat
	go func(id int) {
		_, _ = monitor.CheckNow(id)
	}(int(idBaru))

	c.JSON(http.StatusCreated, gin.H{
		"id":             idBaru,
		"nama":           req.Nama,
		"url":            req.URL,
		"interval_detik": req.IntervalDetik,
		"pesan":          "Monitor berhasil ditambahkan dan sedang dicek",
	})
}

// PUT /api/monitors/:id
func UpdateMonitor(c *gin.Context) {
	id, ok := parseID(c)
	if !ok {
		return
	}

	var req models.UpdateMonitorRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Input tidak valid: pastikan nama, URL, dan interval (10-3600 detik) benar"})
		return
	}

	req.Nama = strings.TrimSpace(req.Nama)
	req.URL = strings.TrimSpace(req.URL)
	if !isValidHTTPURL(req.URL) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "URL harus diawali http:// atau https://"})
		return
	}

	var existingActive bool
	err := config.DB.QueryRow("SELECT is_active FROM monitors WHERE id = ?", id).Scan(&existingActive)
	if err == sql.ErrNoRows {
		c.JSON(http.StatusNotFound, gin.H{"error": "Monitor tidak ditemukan"})
		return
	}
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal membaca data monitor"})
		return
	}

	isActive := existingActive
	if req.IsActive != nil {
		isActive = *req.IsActive
	}

	_, err = config.DB.Exec(
		"UPDATE monitors SET nama = ?, url = ?, interval_detik = ?, is_active = ? WHERE id = ?",
		req.Nama, req.URL, req.IntervalDetik, isActive, id,
	)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal memperbarui monitor"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"pesan":     "Monitor berhasil diperbarui",
		"is_active": isActive,
	})
}

// DELETE /api/monitors/:id
func DeleteMonitor(c *gin.Context) {
	id, ok := parseID(c)
	if !ok {
		return
	}

	res, err := config.DB.Exec("DELETE FROM monitors WHERE id = ?", id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal menghapus monitor"})
		return
	}

	if affected, _ := res.RowsAffected(); affected == 0 {
		c.JSON(http.StatusNotFound, gin.H{"error": "Monitor tidak ditemukan"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"pesan": "Monitor berhasil dihapus"})
}

// GET /api/monitors/:id/logs
func GetMonitorLogs(c *gin.Context) {
	id, ok := parseID(c)
	if !ok {
		return
	}

	var exists int
	if err := config.DB.QueryRow("SELECT COUNT(*) FROM monitors WHERE id = ?", id).Scan(&exists); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal memeriksa data monitor"})
		return
	}
	if exists == 0 {
		c.JSON(http.StatusNotFound, gin.H{"error": "Monitor tidak ditemukan"})
		return
	}

	rows, err := config.DB.Query(
		`SELECT id, monitor_id, status, http_code, response_time_ms, error_message, checked_at
		 FROM check_logs
		 WHERE monitor_id = ?
		 ORDER BY checked_at DESC, id DESC
		 LIMIT 30`,
		id,
	)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal mengambil riwayat log"})
		return
	}
	defer rows.Close()

	logs := []models.CheckLog{}
	for rows.Next() {
		var l models.CheckLog
		var errMsg sql.NullString
		if err := rows.Scan(&l.ID, &l.MonitorID, &l.Status, &l.HTTPCode, &l.ResponseTimeMs, &errMsg, &l.CheckedAt); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal membaca riwayat log"})
			return
		}
		l.ErrorMessage = errMsg.String
		logs = append(logs, l)
	}

	c.JSON(http.StatusOK, gin.H{"data": logs})
}

// POST /api/monitors/:id/check
func CheckMonitorNow(c *gin.Context) {
	id, ok := parseID(c)
	if !ok {
		return
	}

	res, err := monitor.CheckNow(id)
	if err == sql.ErrNoRows {
		c.JSON(http.StatusNotFound, gin.H{"error": "Monitor tidak ditemukan"})
		return
	}
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal menjalankan pengecekan"})
		return
	}

	c.JSON(http.StatusOK, res)
}
