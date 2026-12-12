# PortOps

PortOps adalah aplikasi pembelajaran dan portofolio untuk pengelolaan aset, laporan kerusakan, dan pemeliharaan fasilitas pelabuhan.

## Teknologi dan tanggung jawab

- **React + Vite** (`frontend/`): UI login, dashboard, aset, maintenance, dan notifikasi.
- **Go + Gin** (`backend/api/`): REST API utama, business logic, autentikasi/role, CRUD aset, laporan, Work Order, dan integrasi MySQL.
- **Node.js + Express** (`services/notification/`): menerima event internal dari Go dan menyimpan notifikasi ke MySQL.
- **MySQL 8.4** (`database/`): penyimpanan utama; skema dan seed ada pada migration/seed SQL.
- **GitHub Actions** (`.github/workflows/ci.yml`): test Go/Node dan build frontend saat push/PR.

Go tetap pemilik business logic. Notification Service tidak mengulang aturan aset atau maintenance.

## Status proyek

- Fase 1–7: fondasi, skema, backend, notification service, UI awal, integrasi, dan CI sudah dibuat. CI di branch `main` pernah lulus.
- Pengujian feature branch dan Pull Request sedang diverifikasi.
- **Staging:** dipilih jalur lokal tanpa hosting berbayar. Docker Compose belum disiapkan dan Docker belum terpasang.
- Dokumentasi portofolio akhir dan screenshot masih perlu dilengkapi.

## Menjalankan secara lokal

Salin `.env.example` sebagai `.env`, lalu isi kredensial lokal. Jangan commit `.env` atau membagikan token/secret.

Jalankan migration dan seed MySQL dari root proyek:

```powershell
Get-Content -Raw database\migrations\001_initial_schema.sql | mysql -u root -p
Get-Content -Raw database\migrations\002_user_sessions.sql | mysql -u root -p
Get-Content -Raw database\migrations\003_notification_event_id.sql | mysql -u root -p
Get-Content -Raw database\seeds\001_demo_data.sql | mysql -u root -p
```

Jalankan setiap service di terminal terpisah:

```powershell
cd D:\PortOps\services\notification
npm install
npm start
```

```powershell
cd D:\PortOps\backend\api
go run .
```

```powershell
cd D:\PortOps\frontend
npm install
npm run dev
```

Buka URL Vite yang tercetak di terminal (biasanya `http://localhost:5173`). API memakai port 8080 dan Notification Service port 8090.

Administrator awal dibuat satu kali dari `backend/api` dengan `go run . bootstrap-admin` setelah akun database aplikasi dan `.env` siap.

## Test dan build

```powershell
cd D:\PortOps\backend\api
go test ./...
go vet ./...
go build ./...

cd D:\PortOps\services\notification
npm test

cd D:\PortOps\frontend
npm run build
```

## Dokumentasi

- [Arsitektur](docs/architecture.md)
- [ERD](docs/erd.md)
- [GitHub Actions CI](docs/github-actions.md)
- [Checklist integrasi](docs/integration-checklist.md)
- [Keputusan staging](docs/staging-decision.md)
- [API Go](backend/api/README.md)
- [Notification Service](services/notification/README.md)
