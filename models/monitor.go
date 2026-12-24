package models

import "time"

type Monitor struct {
	ID             int        `json:"id"`
	Nama           string     `json:"nama"`
	URL            string     `json:"url"`
	IntervalDetik  int        `json:"interval_detik"`
	IsActive       bool       `json:"is_active"`
	StatusTerakhir string     `json:"status_terakhir"`
	HTTPCode       int        `json:"http_code"`
	ResponseTimeMs int        `json:"response_time_ms"`
	LastCheckedAt  *time.Time `json:"last_checked_at"`
	CreatedAt      time.Time  `json:"created_at"`
	UptimePersen   float64    `json:"uptime_persen"`
}

type CheckLog struct {
	ID             int64     `json:"id"`
	MonitorID      int       `json:"monitor_id"`
	Status         string    `json:"status"`
	HTTPCode       int       `json:"http_code"`
	ResponseTimeMs int       `json:"response_time_ms"`
	ErrorMessage   string    `json:"error_message"`
	CheckedAt      time.Time `json:"checked_at"`
}

type CreateMonitorRequest struct {
	Nama          string `json:"nama" binding:"required,min=2,max=100"`
	URL           string `json:"url" binding:"required,url"`
	IntervalDetik int    `json:"interval_detik" binding:"required,min=10,max=3600"`
}

type UpdateMonitorRequest struct {
	Nama          string `json:"nama" binding:"required,min=2,max=100"`
	URL           string `json:"url" binding:"required,url"`
	IntervalDetik int    `json:"interval_detik" binding:"required,min=10,max=3600"`
	IsActive      *bool  `json:"is_active"`
}
