package monitor

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"uptime-monitor/models"
)

func TestCheckOne_Up(t *testing.T) {
	var gotUA string
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotUA = r.Header.Get("User-Agent")
		w.WriteHeader(http.StatusOK)
	}))
	defer ts.Close()

	res := CheckOne(models.Monitor{ID: 1, Nama: "Layanan Normal", URL: ts.URL})

	if res.Status != "UP" {
		t.Fatalf("status = %q, ingin %q (err: %s)", res.Status, "UP", res.ErrorMessage)
	}
	if res.HTTPCode != http.StatusOK {
		t.Errorf("http_code = %d, ingin %d", res.HTTPCode, http.StatusOK)
	}
	if res.ErrorMessage != "" {
		t.Errorf("error_message = %q, ingin kosong", res.ErrorMessage)
	}
	if gotUA != "GoUptimeMonitor/1.0" {
		t.Errorf("User-Agent = %q, ingin %q", gotUA, "GoUptimeMonitor/1.0")
	}
}

func TestCheckOne_HTTPErrors(t *testing.T) {
	cases := []struct {
		name     string
		code     int
		wantCode int
		wantMsg  string
	}{
		{name: "not found", code: http.StatusNotFound, wantCode: 404, wantMsg: "HTTP status 404"},
		{name: "server error", code: http.StatusInternalServerError, wantCode: 500, wantMsg: "HTTP status 500"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(tc.code)
			}))
			defer ts.Close()

			res := CheckOne(models.Monitor{ID: 2, Nama: tc.name, URL: ts.URL})

			if res.Status != "DOWN" {
				t.Errorf("status = %q, ingin %q", res.Status, "DOWN")
			}
			if res.HTTPCode != tc.wantCode {
				t.Errorf("http_code = %d, ingin %d", res.HTTPCode, tc.wantCode)
			}
			if res.ErrorMessage != tc.wantMsg {
				t.Errorf("error_message = %q, ingin %q", res.ErrorMessage, tc.wantMsg)
			}
		})
	}
}

func TestCheckOne_InvalidURL(t *testing.T) {
	res := CheckOne(models.Monitor{ID: 3, Nama: "URL Rusak", URL: "://url-tidak-valid"})

	if res.Status != "DOWN" {
		t.Errorf("status = %q, ingin %q", res.Status, "DOWN")
	}
	if res.ErrorMessage == "" {
		t.Error("error_message seharusnya tidak kosong untuk URL tidak valid")
	}
}

func TestCheckOneWithContext_Canceled(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		<-r.Context().Done()
	}))
	defer ts.Close()

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	res := CheckOneWithContext(ctx, models.Monitor{ID: 4, Nama: "Dibatalkan", URL: ts.URL})

	if res.Status != "DOWN" {
		t.Errorf("status = %q, ingin %q", res.Status, "DOWN")
	}
	if res.ErrorMessage == "" {
		t.Error("error_message seharusnya tidak kosong saat context dibatalkan")
	}
}

func TestTruncateMsg(t *testing.T) {
	cases := []struct {
		name string
		in   string
		want int
	}{
		{name: "pendek", in: "timeout", want: len("timeout")},
		{name: "pas 250", in: strings.Repeat("a", 250), want: 250},
		{name: "lebih dari 250", in: strings.Repeat("b", 320), want: 250},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := truncateMsg(tc.in)
			if len(got) != tc.want {
				t.Errorf("panjang hasil = %d, ingin %d", len(got), tc.want)
			}
		})
	}
}
