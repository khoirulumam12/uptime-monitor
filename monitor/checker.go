package monitor

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"net/http"
	"sync"
	"time"
	"uptime-monitor/config"
	"uptime-monitor/models"
	"uptime-monitor/notifier"
)

type CheckResult struct {
	MonitorID      int    `json:"monitor_id"`
	Nama           string `json:"nama"`
	Status         string `json:"status"`
	HTTPCode       int    `json:"http_code"`
	ResponseTimeMs int    `json:"response_time_ms"`
	ErrorMessage   string `json:"error_message"`
}

// Timeout 10 detik wajib agar Goroutine tidak macet selamanya jika target hang
var httpClient = &http.Client{
	Timeout: 10 * time.Second,
}

// CheckOne melakukan HTTP GET ke satu target tanpa context pembatalan
func CheckOne(m models.Monitor) CheckResult {
	return CheckOneWithContext(context.Background(), m)
}

// CheckOneWithContext melakukan HTTP GET yang bisa dibatalkan saat server shutdown
func CheckOneWithContext(ctx context.Context, m models.Monitor) CheckResult {
	res := CheckResult{
		MonitorID: m.ID,
		Nama:      m.Nama,
		Status:    "DOWN",
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, m.URL, nil)
	if err != nil {
		res.ErrorMessage = truncateMsg(err.Error())
		return res
	}
	req.Header.Set("User-Agent", "GoUptimeMonitor/1.0")

	start := time.Now()
	resp, err := httpClient.Do(req)
	res.ResponseTimeMs = int(time.Since(start).Milliseconds())

	if err != nil {
		res.ErrorMessage = truncateMsg(err.Error())
		return res
	}
	defer resp.Body.Close()

	res.HTTPCode = resp.StatusCode
	if resp.StatusCode >= 200 && resp.StatusCode < 400 {
		res.Status = "UP"
	} else {
		res.ErrorMessage = fmt.Sprintf("HTTP status %d", resp.StatusCode)
	}

	return res
}

// SaveResult menyimpan riwayat ke check_logs, memperbarui status terakhir, dan memicu alert bila berubah
func SaveResult(res CheckResult) {
	var prevStatus, targetURL string
	prevErr := config.DB.QueryRow(
		"SELECT status_terakhir, url FROM monitors WHERE id = ?",
		res.MonitorID,
	).Scan(&prevStatus, &targetURL)
	if prevErr != nil {
		log.Printf("[CHECKER] Gagal membaca status sebelumnya monitor %d: %v", res.MonitorID, prevErr)
	}

	errMsg := sql.NullString{
		String: res.ErrorMessage,
		Valid:  res.ErrorMessage != "",
	}

	_, err := config.DB.Exec(
		`INSERT INTO check_logs (monitor_id, status, http_code, response_time_ms, error_message)
		 VALUES (?, ?, ?, ?, ?)`,
		res.MonitorID, res.Status, res.HTTPCode, res.ResponseTimeMs, errMsg,
	)
	if err != nil {
		log.Printf("[CHECKER] Gagal menyimpan log monitor %d: %v", res.MonitorID, err)
	}

	_, err = config.DB.Exec(
		`UPDATE monitors
		 SET status_terakhir = ?, http_code = ?, response_time_ms = ?, last_checked_at = NOW()
		 WHERE id = ?`,
		res.Status, res.HTTPCode, res.ResponseTimeMs, res.MonitorID,
	)
	if err != nil {
		log.Printf("[CHECKER] Gagal memperbarui monitor %d: %v", res.MonitorID, err)
	}

	log.Printf("[CHECKER] %s -> %s (%d | %dms)", res.Nama, res.Status, res.HTTPCode, res.ResponseTimeMs)

	// Kirim notifikasi hanya saat transisi status agar tidak spam
	if prevErr == nil && prevStatus != res.Status {
		isDownAlert := res.Status == "DOWN"
		isRecoveredAlert := prevStatus == "DOWN" && res.Status == "UP"

		if isDownAlert || isRecoveredAlert {
			go notifier.SendAlert(
				res.Nama,
				targetURL,
				prevStatus,
				res.Status,
				res.HTTPCode,
				res.ResponseTimeMs,
				res.ErrorMessage,
			)
		}
	}
}

// CheckNow menjalankan pengecekan langsung untuk 1 monitor
func CheckNow(monitorID int) (*CheckResult, error) {
	var m models.Monitor
	err := config.DB.QueryRow(
		"SELECT id, nama, url, interval_detik, is_active FROM monitors WHERE id = ?",
		monitorID,
	).Scan(&m.ID, &m.Nama, &m.URL, &m.IntervalDetik, &m.IsActive)
	if err != nil {
		return nil, err
	}

	res := CheckOne(m)
	SaveResult(res)
	return &res, nil
}

// Start menjalankan background scheduler dan berhenti rapi saat ctx dibatalkan
func Start(ctx context.Context) {
	log.Println("[CHECKER] Background monitor dimulai...")
	if notifier.IsConfigured() {
		log.Println("[CHECKER] Notifikasi Telegram aktif")
	} else {
		log.Println("[CHECKER] Notifikasi Telegram nonaktif (set TELEGRAM_BOT_TOKEN & TELEGRAM_CHAT_ID)")
	}

	results := make(chan CheckResult, 100)

	var consumerWG sync.WaitGroup
	consumerWG.Add(1)
	go func() {
		defer consumerWG.Done()
		for res := range results {
			SaveResult(res)
		}
	}()

	var workerWG sync.WaitGroup
	lastRun := make(map[int]time.Time)

	// Pengecekan pertama langsung dijalankan saat server menyala
	runDueChecks(ctx, lastRun, results, &workerWG)

	// Scheduler mengecek tiap 5 detik target mana yang sudah jatuh tempo
	ticker := time.NewTicker(5 * time.Second)
	defer ticker.Stop()

loop:
	for {
		select {
		case <-ctx.Done():
			log.Println("[CHECKER] Sinyal berhenti diterima, menunggu pengecekan aktif selesai...")
			break loop
		case <-ticker.C:
			runDueChecks(ctx, lastRun, results, &workerWG)
		}
	}

	// Urutan wajib: tunggu semua worker selesai -> tutup channel -> tunggu consumer selesai
	workerWG.Wait()
	close(results)
	consumerWG.Wait()
	log.Println("[CHECKER] Background monitor berhenti dengan rapi")
}

func runDueChecks(ctx context.Context, lastRun map[int]time.Time, results chan<- CheckResult, workerWG *sync.WaitGroup) {
	if ctx.Err() != nil {
		return
	}

	rows, err := config.DB.QueryContext(
		ctx,
		"SELECT id, nama, url, interval_detik, is_active FROM monitors WHERE is_active = 1",
	)
	if err != nil {
		if ctx.Err() == nil {
			log.Printf("[CHECKER] Gagal membaca daftar monitor: %v", err)
		}
		return
	}
	defer rows.Close()

	active := []models.Monitor{}
	activeIDs := make(map[int]bool)

	for rows.Next() {
		var m models.Monitor
		if err := rows.Scan(&m.ID, &m.Nama, &m.URL, &m.IntervalDetik, &m.IsActive); err != nil {
			log.Printf("[CHECKER] Gagal membaca baris monitor: %v", err)
			continue
		}
		active = append(active, m)
		activeIDs[m.ID] = true
	}

	if err := rows.Err(); err != nil {
		if ctx.Err() == nil {
			log.Printf("[CHECKER] Error membaca baris monitor: %v", err)
		}
		return
	}

	// Bersihkan cache untuk monitor yang sudah dihapus atau dijeda
	for id := range lastRun {
		if !activeIDs[id] {
			delete(lastRun, id)
		}
	}

	for _, m := range active {
		if ctx.Err() != nil {
			return
		}

		last, pernah := lastRun[m.ID]
		if !pernah || time.Since(last) >= time.Duration(m.IntervalDetik)*time.Second {
			lastRun[m.ID] = time.Now()

			workerWG.Add(1)
			go func(target models.Monitor) {
				defer workerWG.Done()
				res := CheckOneWithContext(ctx, target)

				// Hindari log DOWN palsu atau alert Telegram akibat request dibatalkan saat shutdown
				if ctx.Err() != nil && res.Status == "DOWN" {
					return
				}
				results <- res
			}(m)
		}
	}
}

func truncateMsg(msg string) string {
	if len(msg) > 250 {
		return msg[:250]
	}
	return msg
}
