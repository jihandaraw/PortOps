# Notification Service PortOps

Service Express ini hanya menerima event dari API Go dan menyimpan notifikasi ke tabel MySQL. Ia tidak menjalankan business logic aset atau maintenance.

## Konfigurasi

Service membaca `.env` di root repository. Isi `PORTOPS_NOTIFICATION_SECRET` dengan nilai acak lokal yang sama untuk Go dan Node, serta gunakan akun database yang punya izin `SELECT` dan `INSERT` pada database `portops`.

Jalankan migration `database/migrations/003_notification_event_id.sql` sekali sebelum service menerima event.

## Menjalankan dan memeriksa

```powershell
cd D:\PortOps\services\notification
npm start
```

`GET /health` memeriksa service dan koneksi database. `POST /events` hanya menerima tipe event yang diizinkan dengan header `X-Notification-Secret`. `event_id` unik membuat penerimaan ulang idempotent.

Tipe event: `damage_report.created`, `damage_report.status_changed`, `work_order.created`, dan `work_order.status_changed`. Notifikasi saat ini bersifat broadcast (`user_id` null), sehingga belum menjadi inbox personal.

## Test

```powershell
npm test
```

Test memeriksa validasi payload, autentikasi shared secret, dan penerimaan event memakai fake database pool.
