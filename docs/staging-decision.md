# Keputusan staging PortOps

## Pilihan saat ini

Staging direncanakan berjalan lokal dengan Docker Compose. Tidak ada VPS/layanan cloud yang akan dibuat, sehingga belum ada biaya hosting dan belum ada URL publik.

## Status implementasi

- Docker Compose disetujui sebagai cara menjalankan stack, tetapi Docker belum terdeteksi di komputer development.
- File Compose, container image, dan workflow continuous deployment belum dibuat.
- CI GitHub tetap berjalan untuk test dan build. CD ke staging menjadi langkah setelah Docker lokal disiapkan dan konfigurasi Compose diverifikasi.

## Batasan

Staging lokal hanya dapat diakses dari komputer/jejaring lokal sesuai konfigurasi. Ia tidak menggantikan environment publik untuk demonstrasi jarak jauh. Jika kelak perlu URL publik, hosting dan batas biaya akan ditinjau terpisah; tidak ada resource cloud yang dibuat dari keputusan ini.
