# Fase 6 - Checklist Integrasi

## Automated checks lokal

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

Go tests memeriksa transisi status, CORS preflight untuk origin Vite, dan akses profil tanpa token. Test Notification Service menggunakan fake MySQL pool untuk validasi event, shared secret, dan penyimpanan event. Frontend diuji dengan build Vite; automated browser interaction test belum dipasang.

## Manual end-to-end terverifikasi

- API Go terhubung ke MySQL dan health check database mengembalikan `ok`.
- Login administrator, profil, dan role berjalan.
- Aset demo terbaca di API dan UI.
- Laporan dibuat, diverifikasi, menjadi Work Order, dicatat maintenance, lalu diselesaikan.
- API Go menerima HTTP 202 dari Notification Service; Node mengonfirmasi event tersimpan di MySQL.
- UI React login, dashboard, aset, maintenance, dan notifikasi diperiksa melalui browser.

## Pemeriksaan sebelum demo lokal

Jalankan MySQL, Notification Service (8090), API Go (8080), dan Vite (5173). Verifikasi login, `/health/db`, dan dashboard. Semua nilai rahasia dibaca dari `.env` lokal.
