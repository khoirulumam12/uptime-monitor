package notifier

import (
	"bytes"
	"encoding/json"
	"fmt"
	"html"
	"io"
	"log"
	"net/http"
	"os"
	"strings"
	"time"
)

var telegramClient = &http.Client{
	Timeout: 10 * time.Second,
}

type telegramMessage struct {
	ChatID                string `json:"chat_id"`
	Text                  string `json:"text"`
	ParseMode             string `json:"parse_mode"`
	DisableWebPagePreview bool   `json:"disable_web_page_preview"`
}

// IsConfigured mengecek apakah token dan chat ID Telegram sudah diatur
func IsConfigured() bool {
	return strings.TrimSpace(os.Getenv("TELEGRAM_BOT_TOKEN")) != "" &&
		strings.TrimSpace(os.Getenv("TELEGRAM_CHAT_ID")) != ""
}

// SendAlert mengirim notifikasi perubahan status monitor ke Telegram
func SendAlert(nama, targetURL, prevStatus, newStatus string, httpCode, responseTimeMs int, errMsg string) {
	token := strings.TrimSpace(os.Getenv("TELEGRAM_BOT_TOKEN"))
	chatID := strings.TrimSpace(os.Getenv("TELEGRAM_CHAT_ID"))
	if token == "" || chatID == "" {
		return
	}

	header := "🟢 <b>PULIH: Layanan Kembali UP</b>"
	if newStatus == "DOWN" {
		header = "🔴 <b>ALERT: Layanan DOWN</b>"
	}

	var b strings.Builder
	fmt.Fprintf(&b, "%s\n\n", header)
	fmt.Fprintf(&b, "<b>Layanan:</b> %s\n", html.EscapeString(nama))
	fmt.Fprintf(&b, "<b>URL:</b> %s\n", html.EscapeString(targetURL))
	fmt.Fprintf(&b, "<b>Transisi:</b> %s → %s\n", html.EscapeString(prevStatus), html.EscapeString(newStatus))
	if httpCode > 0 {
		fmt.Fprintf(&b, "<b>HTTP Code:</b> %d\n", httpCode)
	}
	fmt.Fprintf(&b, "<b>Latency:</b> %d ms\n", responseTimeMs)
	if newStatus == "DOWN" && errMsg != "" {
		fmt.Fprintf(&b, "<b>Error:</b> %s\n", html.EscapeString(errMsg))
	}
	fmt.Fprintf(&b, "<b>Waktu:</b> %s", time.Now().Format("02 Jan 2006 15:04:05 MST"))

	payload := telegramMessage{
		ChatID:                chatID,
		Text:                  b.String(),
		ParseMode:             "HTML",
		DisableWebPagePreview: true,
	}

	body, err := json.Marshal(payload)
	if err != nil {
		log.Printf("[TELEGRAM] Gagal menyusun JSON notifikasi: %v", err)
		return
	}

	endpoint := fmt.Sprintf("https://api.telegram.org/bot%s/sendMessage", token)
	resp, err := telegramClient.Post(endpoint, "application/json", bytes.NewReader(body))
	if err != nil {
		// Sengaja tidak mencetak error mentah agar URL berisi bot token tidak bocor ke log
		log.Printf("[TELEGRAM] Gagal menghubungi API Telegram untuk %s", nama)
		return
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 300 {
		respBody, _ := io.ReadAll(io.LimitReader(resp.Body, 500))
		log.Printf("[TELEGRAM] Gagal kirim notifikasi (HTTP %d): %s", resp.StatusCode, string(respBody))
		return
	}

	log.Printf("[TELEGRAM] Notifikasi %s terkirim untuk %s", newStatus, nama)
}
