# API utama PortOps

# API utama PortOps

API Go/Gin adalah REST API utama dan pemilik business logic PortOps. Backend terhubung ke MySQL dan menyediakan autentikasi berbasis sesi, role, operasi aset, laporan kerusakan, Work Order, catatan maintenance, dan pengiriman event notifikasi.

## Konfigurasi lokal

Salin `.env.example` dari root proyek menjadi `.env`, lalu isi password akun aplikasi MySQL lokal. Jangan gunakan akun `root` dari aplikasi dan jangan commit `.env`.

Buat akun database aplikasi dari sesi MySQL root (pilih password lokal Anda sendiri):

```sql
CREATE USER IF NOT EXISTS 'portops_app'@'localhost' IDENTIFIED BY 'PASSWORD_LOKAL_ANDA';
GRANT SELECT, INSERT, UPDATE, DELETE ON portops.* TO 'portops_app'@'localhost';
```

Gunakan password yang sama pada `PORTOPS_DB_PASSWORD` di `.env`. Jangan kirim atau commit password tersebut.

## Menjalankan

Dari folder ini:

```powershell
go run .
```

API memakai port `8080` secara default. `GET /health` memeriksa server, dan `GET /health/db` memeriksa koneksi database.

## Akun dan akses

Jalankan migration `database/migrations/002_user_sessions.sql` sebelum menggunakan login. Buat administrator awal satu kali dari folder `backend/api`:

```powershell
go run . bootstrap-admin
```

Nama dan email dimasukkan saat diminta; password dibaca tanpa ditampilkan. Perintah menolak bootstrap jika administrator dengan password aktif sudah ada (akun demo placeholder tidak dihitung).

Login tersedia pada `POST /api/v1/auth/login`. Token bearer digunakan untuk `GET /api/v1/auth/me` dan `POST /api/v1/auth/logout`. Administrator dapat melihat/membuat/menonaktifkan akun melalui `/api/v1/users`; kata sandi baru disimpan sebagai bcrypt hash. Viewer hanya dapat membaca aset, staff dapat membuat dan mengubah aset, administrator dapat menghapus aset.

## Endpoint maintenance

- `POST/GET /api/v1/reports`: membuat dan melihat laporan kerusakan (semua role terautentikasi).
- `PATCH /api/v1/reports/:id/status`: transisi status laporan, hanya administrator/staff.
- `POST/GET /api/v1/work-orders`: membuat WO dari laporan terverifikasi dan melihat daftar WO.
- `PATCH /api/v1/work-orders/:id/status`: mulai, selesaikan, atau batalkan WO.
- `POST /api/v1/work-orders/:id/records`: catatan tindakan dan tindak lanjut maintenance.

Transisi laporan: `reported → verified → in_progress → completed`, atau `reported → rejected`. WO dibuat dari laporan verified; pembuatan WO mengubah laporan ke in_progress. Status WO: `open → in_progress → completed` atau `cancelled` dari open/in_progress. Penyelesaian WO menandai laporan terkait completed.

Go mengirim event setelah aksi laporan/WO tersimpan. Tambahkan `PORTOPS_NOTIFICATION_SECRET` ke root `.env`; nilainya harus sama dengan yang dibaca Notification Service. Jika Node sedang tidak tersedia, aksi bisnis tetap tersimpan dan pengiriman dicatat di log Go (retry/outbox belum ada).
