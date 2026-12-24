# Uptime & API Monitor
[![Go CI](https://github.com/khoirulumam12/uptime-monitor/actions/workflows/ci.yml/badge.svg)](https://github.com/khoirulumam12/uptime-monitor/actions/workflows/ci.yml)

Aplikasi web pemantau status website dan endpoint REST API berbasis **Go (Gin)**, **MySQL**, dan **Goroutine** background worker. Setiap target dicek secara paralel sesuai intervalnya, dicatat ke database untuk perhitungan persentase uptime, dilengkapi **notifikasi Telegram otomatis** saat status berubah, dan ditampilkan pada halaman Status Page responsif.

![Dashboard Uptime & API Monitor](docs/dashboard.png)

## Fitur Utama

- **Pemantauan Otomatis (Goroutine & Channel):** Mengecek banyak URL sekaligus di latar belakang dengan timeout 10 detik tanpa memblokir web server.
- **Notifikasi Telegram Anti-Spam:** Mengirim alert otomatis saat layanan berubah menjadi `DOWN` atau pulih kembali ke `UP` (`DOWN → UP`).
- **Status Page Real-Time:** Ringkasan total monitor, status online/offline, rata-rata uptime, rata-rata latency, serta *auto-refresh* setiap 10 detik (bisa dijeda).
- **Manajemen Monitor Lengkap:** Tambah, edit, jeda/aktifkan kembali, hapus monitor, dan tombol **Cek Sekarang** secara instan.
- **Riwayat Log & Grafik Latency:** Menampilkan 30 pengecekan terakhir beserta visualisasi grafik batang *response time*.
- **Filter & Pencarian:** Saring monitor berdasarkan status (`UP`, `DOWN`, `Dijeda`) atau kata kunci nama/URL.
- **Graceful Shutdown & Unit Test:** Menghentikan server HTTP, scheduler Goroutine, dan koneksi MySQL secara rapi saat menerima `SIGINT`/`SIGTERM`, disertai unit test dengan `httptest`.
- **Siap Docker:** Multi-stage `Dockerfile` dan `docker-compose.yml` untuk menjalankan aplikasi dan MySQL sekaligus.

## Tech Stack

- **Backend:** Go (`net/http`, `database/sql`, Goroutine, Channel, `context`, `sync.WaitGroup`)
- **Framework:** [Gin](https://github.com/gin-gonic/gin)
- **Database:** MySQL (`github.com/go-sql-driver/mysql`) dengan connection pool
- **Notifikasi:** Telegram Bot API (standard library `net/http`)
- **Frontend:** HTML, Tailwind CSS, Vanilla JavaScript (`fetch` API)
- **Testing & Container:** `testing` / `net/http/httptest`, Docker & Docker Compose

## Struktur Proyek

```text
uptime-monitor/
├── config/
│   └── database.go          # Koneksi MySQL & connection pool
├── models/
│   └── monitor.go           # Struct data & request validation
├── monitor/
│   ├── checker.go           # Background scheduler (Goroutine, Channel, Context)
│   └── checker_test.go      # Unit test logika checker
├── notifier/
│   └── telegram.go          # Notifikasi alert Telegram
├── handlers/
│   └── monitor_handler.go   # Handler REST API CRUD & log
├── templates/
│   └── index.html           # Halaman Status Page
├── docs/
│   └── dashboard.png        # Screenshot tampilan aplikasi
├── database.sql             # Skema database & data awal
├── Dockerfile
├── docker-compose.yml
├── .dockerignore
├── .env.example
├── .gitignore
├── go.mod
├── go.sum
└── main.go                  # Entry point, routing & graceful shutdown
```

## Cara Menjalankan

### Opsi A — Lokal (Go + XAMPP)

1. **Clone repositori**
   ```bash
   git clone [https://github.com/khoirulumam12/uptime-monitor.git](https://github.com/khoirulumam12/uptime-monitor.git)
   cd uptime-monitor
   ```

2. **Siapkan database MySQL**
   - Jalankan **MySQL** (misalnya melalui XAMPP).
   - Impor file `database.sql` lewat phpMyAdmin atau terminal MySQL.

3. **Jalankan aplikasi (opsional: aktifkan Telegram di PowerShell)**
   ```powershell
   $env:TELEGRAM_BOT_TOKEN="TOKEN_BOT_KAMU"
   $env:TELEGRAM_CHAT_ID="CHAT_ID_KAMU"
   go run main.go
   ```
   Akses **`http://localhost:8080`**.

### Opsi B — Docker Compose

1. *(Opsional)* Salin `.env.example` menjadi `.env`, lalu isi `TELEGRAM_BOT_TOKEN` dan `TELEGRAM_CHAT_ID`.
2. Jalankan container (pastikan server lokal di port `8080` sudah berhenti):
   ```bash
   docker compose up --build -d
   ```
3. Akses **`http://localhost:8080`**. MySQL di dalam container terekspos di port host `3307` agar tidak bentrok dengan XAMPP.
4. Untuk menghentikan: `docker compose down`.

## Environment Variables

| Variabel | Default | Keterangan |
| :--- | :--- | :--- |
| `APP_ADDR` | `localhost:8080` | Alamat bind HTTP server (Docker memakai `:8080`) |
| `DB_HOST` | `127.0.0.1` | Host MySQL |
| `DB_PORT` | `3306` | Port MySQL |
| `DB_USER` | `root` | Username MySQL |
| `DB_PASS` | *(kosong)* | Password MySQL |
| `DB_NAME` | `db_uptime_monitor` | Nama database |
| `TELEGRAM_BOT_TOKEN` | *(kosong)* | Token bot dari `@BotFather` (opsional) |
| `TELEGRAM_CHAT_ID` | *(kosong)* | Chat ID tujuan notifikasi (opsional) |

## Pengujian

```bash
go vet ./...
go test -v ./...
```

## Endpoint API

| Method | Endpoint | Deskripsi |
| :--- | :--- | :--- |
| `GET` | `/api/health` | Status kesehatan server dan koneksi database |
| `GET` | `/api/monitors` | Daftar seluruh monitor beserta ringkasan & persentase uptime |
| `POST` | `/api/monitors` | Tambah monitor baru (validasi JSON + cek pertama otomatis) |
| `PUT` | `/api/monitors/:id` | Perbarui data monitor atau status aktif/jeda |
| `DELETE` | `/api/monitors/:id` | Hapus monitor beserta seluruh riwayat log (`CASCADE`) |
| `GET` | `/api/monitors/:id/logs` | Ambil 30 riwayat pengecekan terakhir |
| `POST` | `/api/monitors/:id/check` | Jalankan pengecekan manual secara langsung |

## Dibuat Oleh

**Khoirul Umam** — [Portofolio](https://khoirulumam12.github.io/portofolio)