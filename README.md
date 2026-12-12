# PortOps

PortOps adalah proyek pembelajaran untuk pengelolaan aset dan pemeliharaan fasilitas pelabuhan.

## Arsitektur awal

- `frontend/`: aplikasi React untuk antarmuka pengguna.
- `backend/api/`: API utama Go dengan Gin; memegang business logic, validasi, autentikasi, dan akses data MySQL.
- `services/notification/`: service Node.js dengan Express untuk menerima event dari API Go dan mengelola notifikasi.
- `database/`: lokasi migration dan seed data MySQL.
- `docs/`: dokumentasi desain dan penggunaan.
- `.github/workflows/`: workflow GitHub Actions.
- `docs/github-actions.md`: uraian trigger dan job CI.

Alur awal: browser → React → API Go/Gin → MySQL. API Go mengirim event notifikasi ke Express; service notifikasi menyimpan/memproses notifikasi sesuai desain database.

## Prasyarat

- Git, Go, Node.js, npm, dan MySQL Server/Client.
- Go dan MySQL belum terdeteksi pada PATH saat inisialisasi.

## Status

Fase 1 – kerangka dan dokumentasi awal. Fitur aplikasi, skema database, serta workflow CI akan dikerjakan pada fase berikutnya.
