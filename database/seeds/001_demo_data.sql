USE portops;

INSERT INTO roles (name, description) VALUES
  ('administrator', 'Mengelola data dan akun sistem'),
  ('maintenance_staff', 'Menangani laporan dan pekerjaan maintenance'),
  ('viewer', 'Melihat data dan ringkasan')
ON DUPLICATE KEY UPDATE description = VALUES(description);

INSERT INTO locations (code, name, description) VALUES
  ('DERMAGA-A', 'Dermaga A', 'Area dermaga utama'),
  ('GUDANG-1', 'Gudang Peralatan 1', 'Area penyimpanan dan peralatan')
ON DUPLICATE KEY UPDATE name = VALUES(name), description = VALUES(description);

INSERT INTO asset_categories (name, description) VALUES
  ('Dermaga', 'Struktur dan fasilitas tambat kapal'),
  ('Crane', 'Peralatan angkat pelabuhan'),
  ('Forklift', 'Kendaraan pengangkut barang'),
  ('Sistem Kelistrikan', 'Panel dan instalasi listrik')
ON DUPLICATE KEY UPDATE description = VALUES(description);

-- Akun demo memakai hash placeholder non-login. Ganti dengan hash bcrypt sebelum autentikasi dibuat.
INSERT INTO users (role_id, full_name, email, password_hash)
SELECT r.id, v.full_name, v.email, 'DEMO_HASH_REPLACE_BEFORE_AUTH'
FROM (SELECT 'administrator' AS role_name, 'Admin Demo' AS full_name, 'admin.demo@portops.local' AS email
      UNION ALL SELECT 'maintenance_staff', 'Staff Demo', 'staff.demo@portops.local'
      UNION ALL SELECT 'viewer', 'Viewer Demo', 'viewer.demo@portops.local') v
JOIN roles r ON r.name = v.role_name
ON DUPLICATE KEY UPDATE full_name = VALUES(full_name);

INSERT INTO assets (asset_code, name, category_id, location_id, manufacturer, model, condition_status, description)
SELECT v.asset_code, v.name, c.id, l.id, v.manufacturer, v.model, v.condition_status, v.description
FROM (SELECT 'AST-CRN-001' AS asset_code, 'Harbor Crane 01' AS name, 'Crane' AS category_name,
             'DERMAGA-A' AS location_code, 'DemoWorks' AS manufacturer, 'HC-100' AS model,
             'good' AS condition_status, 'Crane demonstrasi untuk data awal' AS description
      UNION ALL SELECT 'AST-FLT-001', 'Forklift 01', 'Forklift', 'GUDANG-1', 'DemoWorks', 'FL-20',
             'needs_attention', 'Forklift demonstrasi; perlu inspeksi berkala') v
JOIN asset_categories c ON c.name = v.category_name
JOIN locations l ON l.code = v.location_code
ON DUPLICATE KEY UPDATE name = VALUES(name), condition_status = VALUES(condition_status);

INSERT INTO asset_condition_history (asset_id, changed_by, previous_condition, new_condition, note)
SELECT a.id, u.id, NULL, a.condition_status, 'Kondisi awal data demonstrasi'
FROM assets a
JOIN users u ON u.email = 'admin.demo@portops.local'
WHERE a.asset_code IN ('AST-CRN-001','AST-FLT-001')
  AND NOT EXISTS (SELECT 1 FROM asset_condition_history h WHERE h.asset_id = a.id);
