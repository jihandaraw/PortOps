# Arsitektur awal PortOps

## Batas tanggung jawab

- React menangani tampilan dan interaksi pengguna.
- Go + Gin menjadi API utama, sumber business logic, validasi, autentikasi/otorisasi, dan akses MySQL.
- Node.js + Express hanya menerima serta memproses event notifikasi yang dikirim API utama.
- MySQL menjadi penyimpanan utama. Rancangan tabel dan relasi akan ditentukan di Fase 2.

## Alur komunikasi

1. Pengguna berinteraksi dengan frontend React.
2. React mengirim permintaan REST ke API Go/Gin.
3. API Go menjalankan validasi dan aturan bisnis, kemudian membaca/menulis data ke MySQL.
4. Untuk event yang perlu diberitahukan, API Go mengirim event HTTP ke service Express menggunakan shared secret dari `.env`.
5. Service Express memvalidasi event, menyimpan notifikasi ke MySQL dengan `event_id` unik, sehingga retry event yang sama tidak membuat baris duplikat.

Pengiriman saat ini sinkron dengan timeout singkat. Jika service notifikasi sedang mati, API mencatat error pengiriman dan transaksi bisnis tetap berhasil; pola retry/outbox belum diterapkan.

## Keputusan awal

Repositori menggunakan satu root agar mudah dipelajari dan dikelola sebagai portofolio. Tiap komponen memiliki direktori sendiri. Tidak ada service kedua yang menggandakan aturan bisnis Go.
