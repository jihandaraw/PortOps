# Frontend PortOps

Frontend memakai React dan Vite. Saat development, Vite tersedia di `http://localhost:5173` dan berkomunikasi dengan API Go pada `http://localhost:8080`.

```powershell
cd D:\PortOps\frontend
npm install
npm run dev
```

Build produksi lokal:

```powershell
npm run build
```

Halaman saat ini mencakup login, dashboard ringkas, daftar/filter/tambah aset, laporan dan Work Order, serta daftar notifikasi. Session token disimpan di `localStorage`; logout mencabut sesi pada API.

API Go perlu berjalan dan MySQL harus bisa diakses. Untuk CORS, development mengizinkan origin Vite `localhost:5173` dan `127.0.0.1:5173`.
