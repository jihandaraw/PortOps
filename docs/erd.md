# ERD PortOps — Fase 2

```mermaid
erDiagram
    ROLES ||--o{ USERS : grants
    ASSET_CATEGORIES ||--o{ ASSETS : classifies
    LOCATIONS ||--o{ ASSETS : places
    ASSETS ||--o{ DAMAGE_REPORTS : receives
    USERS ||--o{ DAMAGE_REPORTS : reports
    DAMAGE_REPORTS o|--o| WORK_ORDERS : creates
    ASSETS ||--o{ WORK_ORDERS : serviced_by
    USERS ||--o{ WORK_ORDERS : assigned_or_creates
    ASSETS ||--o{ ASSET_CONDITION_HISTORY : tracks
    USERS o|--o{ ASSET_CONDITION_HISTORY : changes
    WORK_ORDERS ||--o{ MAINTENANCE_RECORDS : records
    USERS o|--o{ MAINTENANCE_RECORDS : performs
    USERS o|--o{ NOTIFICATIONS : receives
    USERS o|--o{ ACTIVITY_LOGS : performs
```

## Tabel dan relasi utama

- `roles` ke `users`: satu role dapat dimiliki banyak akun.
- `asset_categories` dan `locations` masing-masing mengelompokkan banyak `assets`.
- `assets` memiliki banyak `damage_reports`, `work_orders`, dan `asset_condition_history`.
- `damage_reports` boleh memiliki satu WO; `work_orders.damage_report_id` unik dan nullable agar WO preventif dimungkinkan.
- `work_orders` memiliki banyak `maintenance_records` untuk catatan tindakan dan tindak lanjut.
- `notifications` dan `activity_logs` bersifat historis; `user_id` nullable agar event sistem juga dapat dicatat.

## Asumsi rancangan

Status laporan mengikuti `reported`, `verified`, `in_progress`, `completed`, dan `rejected`. Status WO dipisahkan menjadi `open`, `in_progress`, `completed`, dan `cancelled`; business logic nantinya mengoordinasikan status keduanya.

Penghapusan aset dan akun memakai penanda `is_active` agar referensi riwayat tidak hilang. Foreign key tidak menghapus data historis secara cascading. Kondisi aset aktif ada di tabel aset untuk pembacaan cepat, sedangkan tabel histori menyimpan perubahan.

Seed akun demo memakai string hash placeholder yang tidak dapat digunakan untuk login. Fase autentikasi harus menggantinya dengan hash bcrypt sungguhan.
