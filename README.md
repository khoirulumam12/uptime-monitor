# Uptime & API Monitor

Aplikasi web pemantau status website dan endpoint REST API berbasis **Go (Gin)**, **MySQL**, dan **Goroutine** background worker. Setiap target dicek secara paralel sesuai intervalnya, dicatat ke database untuk perhitungan persentase uptime, dan ditampilkan pada halaman Status Page responsif.

![Dashboard Uptime & API Monitor](docs/dashboard.png)

## Fitur Utama

- **Pemantauan Otomatis (Goroutine & Channel):** Mengecek banyak URL sekaligus di latar belakang dengan timeout 10 detik tanpa memblokir web server.
- **Status Page Real-Time:** Ringkasan total monitor, status online/offline, rata-rata uptime, rata-rata latency, serta *auto-refresh* setiap 10 detik (bisa dijeda).
- **Manajemen Monitor Lengkap:** Tambah, edit, jeda/aktifkan kembali, hapus monitor, dan tombol **Cek Sekarang** secara instan.
- **Riwayat Log & Grafik Latency:** Menampilkan 30 pengecekan terakhir beserta visualisasi grafik batang *response time*.
- **Filter & Pencarian:** Saring monitor berdasarkan status (`UP`, `DOWN`, `Dijeda`) atau kata kunci nama/URL.
- **Proteksi Dasar & Validasi:** Validasi input URL (`http`/`https`) dan interval (10–3600 detik), prepared statement SQL, serta sanitasi tampilan di frontend.

## Tech Stack

- **Backend:** Go (`net/http`, `database/sql`, Goroutine & Channel)
- **Framework:** [Gin](https://github.com/gin-gonic/gin)
- **Database:** MySQL (`github.com/go-sql-driver/mysql`) dengan connection pool
- **Frontend:** HTML, Tailwind CSS, Vanilla JavaScript (`fetch` API)

## Struktur Proyek

```text
uptime-monitor/
├── config/
│   └── database.go          # Koneksi MySQL & connection pool
├── models/
│   └── monitor.go           # Struct data & request validation
├── monitor/
│   └── checker.go           # Background scheduler (Goroutine & Channel)
├── handlers/
│   └── monitor_handler.go   # Handler REST API CRUD & log
├── templates/
│   └── index.html           # Halaman Status Page
├── docs/
│   └── dashboard.png        # Screenshot tampilan aplikasi
├── database.sql             # Skema database & data awal
├── .gitignore
├── go.mod
├── go.sum
└── main.go                  # Entry point & routing
```

## Cara Menjalankan di Lokal

1. **Clone repositori**
   ```bash
   git clone [https://github.com/khoirulumam12/uptime-monitor.git](https://github.com/khoirulumam12/uptime-monitor.git)
   cd uptime-monitor
   ```

2. **Siapkan database MySQL**
   - Jalankan **MySQL** (misalnya melalui XAMPP).
   - Impor file `database.sql` lewat phpMyAdmin atau terminal MySQL.

3. **Sesuaikan konfigurasi (opsional)**
   Aplikasi memakai default XAMPP (`root`, tanpa password, `127.0.0.1:3306`, database `db_uptime_monitor`). Untuk mengubahnya, atur environment variable berikut:
   `DB_USER`, `DB_PASS`, `DB_HOST`, `DB_PORT`, `DB_NAME`.

4. **Jalankan aplikasi**
   ```bash
   go mod tidy
   go run main.go
   ```

5. **Buka di browser**
   Akses `http://localhost:8080`.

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

## Rencana Pengembangan

- Notifikasi otomatis (Telegram / Discord Webhook) saat status berubah menjadi `DOWN` atau pulih ke `UP`.
- Dukungan Docker (`Dockerfile` & `docker-compose.yml`).
- Graceful shutdown untuk menutup scheduler dan koneksi database secara aman.

## Dibuat Oleh

**Khoirul Umam** — [Portofolio](https://khoirulumam12.github.io/portofolio)