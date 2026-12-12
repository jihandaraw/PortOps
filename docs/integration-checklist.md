# Fase 6 — Checklist Integrasi

## Automated checks

```powershell
cd D:\PortOps\backend\api
go test ./...
go build ./...

cd D:\PortOps\services\notification
npm test

cd D:\PortOps\frontend
npm run build
```

Go tests mencakup transisi status, preflight CORS untuk origin Vite, dan penolakan profil tanpa token. Notification Service tests memakai fake MySQL pool untuk validasi event, shared secret, dan penyimpanan event. Frontend diverifikasi dengan build Vite; test interaksi browser otomatis belum dipasang.

## Manual end-to-end yang sudah diverifikasi

- API Go terhubung ke MySQL dan health check database mengembalikan `ok`.
- Login administrator dan endpoint profil berjalan.
- Aset contoh terbaca melalui API.
- Laporan dibuat, diverifikasi, menjadi Work Order, dicatat maintenance, lalu diselesaikan.
- API Go menerima HTTP 202 dari Notification Service; Node mengonfirmasi event tersimpan di MySQL.
- Pengguna memverifikasi UI React login, dashboard, aset, maintenance, dan notifikasi pada browser.

## Pemeriksaan sebelum demo lokal

Jalankan MySQL, Notification Service (8090), API Go (8080), dan Vite (5173). Pastikan login, `/health/db`, serta tampilan dashboard berhasil. Semua nilai rahasia dibaca dari `.env` lokal.
