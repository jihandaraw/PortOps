# GitHub Actions CI

Workflow `.github/workflows/ci.yml` menjalankan tiga job terpisah pada setiap push ke `main`, `develop`, atau `feature/*`, dan setiap pull request ke `main` atau `develop`:

1. **Go API:** membaca versi Go dari `backend/api/go.mod`, menjalankan `go test ./...`, `go vet ./...`, lalu `go build ./...`.
2. **Notification Service:** memasang dependency persis dari lockfile dengan `npm ci`, lalu `npm test`.
3. **React frontend:** memasang dependency dari lockfile dengan `npm ci`, lalu `npm run build`.

`workflow_dispatch` juga memungkinkan workflow dijalankan manual dari tab Actions. Permission token workflow dibatasi ke `contents: read`; build dan test ini tidak membutuhkan secret karena test tidak menghubungi database.

## Cara membaca workflow

- `on` menentukan kapan CI berjalan.
- `jobs` membagi pemeriksaan menjadi tiga runner independen.
- `steps` menjalankan checkout, setup toolchain, instalasi lockfile, test, vet, dan build.
- Cache npm/Go menggunakan lockfile/modfile untuk mempercepat eksekusi berikutnya.

## Branch dan Pull Request

Target workflow sudah mencakup branch `main`, `develop`, dan `feature/*`. Branch lokal aktif sekarang `main`, tetapi repository belum memiliki commit maupun remote GitHub. Setelah initial commit, buat branch `develop`, kemudian branch pekerjaan `feature/nama-fitur`. Buka Pull Request dari feature ke develop dan dari develop ke main sesuai kebijakan proyek.

Workflow baru berjalan di GitHub setelah file ini masuk ke branch yang di-push. Belum ada deployment atau secret CI yang dikonfigurasi.
