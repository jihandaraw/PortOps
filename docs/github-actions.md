# GitHub Actions CI

Workflow `.github/workflows/ci.yml` sudah dipush ke repository GitHub. Push ke `main`, `develop`, dan `feature/*` menjalankan tiga job; Pull Request menuju `main` atau `develop` juga menjalankannya.

1. **Go API:** `go test ./...`, `go vet ./...`, dan `go build ./...` menggunakan versi dari `backend/api/go.mod`.
2. **Notification Service:** `npm ci` dan `npm test` di `services/notification`.
3. **React frontend:** `npm ci` dan `npm run build` di `frontend`.

`workflow_dispatch` mengizinkan workflow dijalankan manual dari tab Actions. Permission `GITHUB_TOKEN` dibatasi ke `contents: read`; CI tidak memerlukan secret karena test tidak menghubungi database.

## Branch dan Pull Request

Repository remote adalah `origin` dan branch utama `main`. Alur kerja yang dituju:

1. Buat/pindah ke `develop` dari `main`.
2. Buat branch `feature/nama-fitur` dari `develop`.
3. Push feature branch; CI menjalankan job pada event `push`.
4. Buka PR dari feature branch menuju `develop`; CI berjalan lagi pada event `pull_request`.
5. Setelah review dan CI hijau, merge PR ke `develop`. PR `develop` ke `main` digunakan saat perubahan siap dirilis.

Saat ini hanya branch `main` yang ada. Verifikasi workflow pada feature branch dan PR menuju `main` sedang dilakukan. Belum ada branch protection yang diatur.

## Staging dan CD

Keputusan proyek saat ini adalah **staging lokal tanpa hosting berbayar**. Deployment publik dan workflow CD belum dibuat. Docker Compose direncanakan untuk menjalankan stack lokal setelah Docker tersedia; sampai itu siap, service dijalankan dengan perintah lokal di README.
