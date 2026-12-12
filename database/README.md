# Database PortOps

Fase 2 menetapkan skema relasional MySQL untuk data pengguna, aset, lokasi, kategori, laporan, work order, riwayat kondisi/maintenance, aktivitas, dan notifikasi.

## Berkas

- `migrations/001_initial_schema.sql`: membuat database `portops` dan tabel inti dengan InnoDB, foreign key, indeks, serta kolom waktu.
- `migrations/002_user_sessions.sql`: tabel sesi autentikasi untuk login/logout pada API.
- `migrations/003_notification_event_id.sql`: ID unik untuk mencegah notifikasi event yang sama tersimpan ganda.
- `seeds/001_demo_data.sql`: data demonstrasi yang dapat dijalankan ulang secara aman dengan `INSERT ... ON DUPLICATE KEY UPDATE`.
- `../docs/erd.md`: relasi dan asumsi rancangan.

## Menjalankan di Windows

Buka PowerShell pada root repository. MySQL client akan meminta password root setelah perintah dijalankan; jangan menuliskan password di command line atau commit.

```powershell
Get-Content -Raw database/migrations/001_initial_schema.sql | mysql -u root -p
Get-Content -Raw database/migrations/002_user_sessions.sql | mysql -u root -p
Get-Content -Raw database/migrations/003_notification_event_id.sql | mysql -u root -p
Get-Content -Raw database/seeds/001_demo_data.sql | mysql -u root -p
```

Periksa hasil:

```powershell
mysql -u root -p -e "USE portops; SHOW TABLES; SELECT name FROM asset_categories; SELECT asset_code, name FROM assets;"
```

Nama akun awal di `.env.example` adalah konfigurasi contoh saja. Fase backend akan menyiapkan akses aplikasi dengan privilege terbatas; jangan gunakan akun root dari aplikasi.
