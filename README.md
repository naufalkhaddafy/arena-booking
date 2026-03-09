# Arena Sports - Venue Booking API

Arena Sports adalah backend REST API untuk sistem pemesanan fasilitas olahraga (Billiard, Futsal, Badminton, Tennis, dll). Proyek ini dibangun menggunakan **Golang** dengan framework **Fiber**, **PostgreSQL** sebagai database utama dengan **GORM**, dan **Redis** untuk caching. 

Arsitekturnya menggunakan pola **Clean Architecture** yang ketat sehingga kode mudah dikelola, dites, dan sangat scalable.

## 🚀 Fitur Utama
* **Autentikasi & Otorisasi**: Login & Registrasi dengan JWT Token serta pemisahan role (User & Admin).
* **Manajemen Venue & Lapangan**: Pembuatan dan integrasi venue beserta lapangan di bawahnya.
* **Pemesanan (Booking)**: Booking lapangan dengan algoritma pengecekan bentrok waktu (Time-conflict handling).
* **Caching**: Redis digunakan untuk menyimpan _list_ data venue agar response lebih cepat.
* **Dokumentasi API**: Terintegrasi penuh dengan Swagger (OpenAPI).

## 🛠️ Tech Stack
* **Language**: Golang (1.24+)
* **Framework**: Go Fiber
* **Database**: PostgreSQL (GORM ORM)
* **Cache**: Redis
* **Infrastruktur**: Docker & Docker Compose
* **Dokumentasi**: Swaggo / Swagger

## 📁 Struktur Folder (Clean Architecture)
* `/cmd`: Titik awal aplikasi (`main.go`).
* `/internal/models`: Entitas domain database.
* `/internal/config`: Setup database, Redis, dan loading `.env`.
* `/internal/repository`: Lapisan abstraksi data (Data Access Layer). Berinteraksi dengan GORM.
* `/internal/services`: Bisnis Logik dari aplikasi.
* `/internal/handlers`: HTTP Transport Layer, menghubungkan Fiber requests dengan Services.
* `/internal/middleware`: Proteksi rute menggunakan JWT dan logging server.
* `/internal/routes`: Pendaftaran Endpoint untuk Web Server.
* `/internal/utils`: Skrip bantuan (Pembentuk respon JSON, Token, Validator).
* `/docs`: Dokumentasi dari Swagger.

## ⚙️ Menjalankan Secara Lokal (Docker Setup)

Proyek ini sudah dilengkapi dengan konfigurasi `docker-compose.yml` untuk mempermudah operasional database, cache, maupun aplikasi.

1. **Persiapan Environtment variables**
   Ubah / _Copy_ file `.env.example` menjadi `.env`.
   ```bash
   cp .env.example .env
   ```
2. **Jalankan Aplikasi**
   Gunakan docker atau make system.
   ```bash
   docker-compose up -d --build
   # atau
   make docker-up
   ```
3. **Migrasi Database**
   Aplikasi secara otomatis mendeteksi model dan melakukan "Auto-Migrate" pada saat aplikasi mulai berjalan (startup).

## 📖 Dokumentasi API

Cukup kunjungi endpoint berikut secara lokal di browser Anda apabila aplikasi sudah berjalan:
**[http://localhost:3000/swagger/index.html](http://localhost:3000/swagger/index.html)**

## CI/CD
Terdapat konfigurasi `GitHub Actions` di folder `.github/workflows/ci.yml` yang akan secara otomatis melakukan kompilasi versi GO dan testing apabila ada Pull Request atau Push menuju ke branch `main`.
