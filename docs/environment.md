# Environment development PortOps

Pemeriksaan terakhir pada 13 Desember 2026 di Windows:

| Tool | Versi/status |
|---|---|
| Git | 2.43.0.windows.1 |
| Visual Studio Code | 1.149.0 |
| Go | go1.27.5 windows/amd64 |
| Node.js | v22.22.2 |
| npm | 10.9.7 |
| MySQL Server/Client | MySQL Community Server 8.4.13 |
| Docker | Belum terdeteksi di PATH |
| GitHub CLI (`gh`) | Belum terdeteksi di PATH |

Git remote `origin` menunjuk ke repository GitHub `jihandaraw/PortOps`; branch `main` sudah dipush dan GitHub Actions CI pernah lulus di branch tersebut.

File `.env` hanya untuk mesin lokal dan dikecualikan dari Git. `.env.example` berisi nama konfigurasi serta placeholder, bukan kredensial aktif.

Keputusan deployment saat ini: staging lokal tanpa hosting berbayar. Untuk menjalankan stack dalam Docker Compose, Docker Desktop perlu dipasang terlebih dahulu; alternatif tanpa Docker adalah menjalankan service satu per satu seperti petunjuk README.
