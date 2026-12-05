-- Role akses buatan super admin (D81). Akun berperan sdm (akun admin web) memegang satu atau lebih role;
-- aksesnya gabungan toggle role-role itu. Role is_full (Kepala SDM) memegang semua akses dan tidak bisa diubah.
CREATE TABLE access_roles (
  id          uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  name        text NOT NULL CHECK (char_length(btrim(name)) BETWEEN 1 AND 60),
  description text NOT NULL DEFAULT '' CHECK (char_length(description) <= 300),
  is_full     boolean NOT NULL DEFAULT false,
  sort_order  integer NOT NULL DEFAULT 0,
  created_at  timestamptz NOT NULL DEFAULT now(),
  updated_at  timestamptz NOT NULL DEFAULT now()
);
CREATE UNIQUE INDEX uq_access_roles_name ON access_roles (lower(btrim(name)));
CREATE UNIQUE INDEX uq_access_roles_full ON access_roles ((true)) WHERE is_full;

CREATE TABLE access_role_permissions (
  role_id        uuid NOT NULL REFERENCES access_roles(id) ON DELETE CASCADE,
  permission_key text NOT NULL,
  PRIMARY KEY (role_id, permission_key)
);

CREATE TABLE user_access_roles (
  user_id uuid NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  role_id uuid NOT NULL REFERENCES access_roles(id) ON DELETE RESTRICT,
  PRIMARY KEY (user_id, role_id)
);
CREATE INDEX idx_user_access_roles_role ON user_access_roles (role_id);

-- Isi awal (bisa diubah super admin): Kepala SDM penuh, dan empat bagian SDM.
INSERT INTO access_roles (name, description, is_full, sort_order) VALUES
  ('Kepala SDM', 'Semua akses SDM', true, 0),
  ('Rekrutmen', 'Perangkat, reset wajah, mutasi', false, 1),
  ('Finance', 'Payroll, kasbon, ubar', false, 2),
  ('Pembinaan/Monev', 'E-monev, surat peringatan', false, 3),
  ('Presensi & Cuti', 'Presensi, laporan, lokasi, shift, cuti', false, 4);

INSERT INTO access_role_permissions (role_id, permission_key)
SELECT r.id, k
FROM access_roles r
CROSS JOIN LATERAL unnest(
  ARRAY['org:write', 'employee:read', 'employee:write', 'user:manage', 'user:reset', 'approval:act',
        'announcement:manage', 'dashboard:read', 'approval_flow:manage', 'audit:read'] ||
  CASE r.name
    WHEN 'Rekrutmen' THEN ARRAY['device:review', 'face:reset', 'transfer:read', 'approval:pool_transfer']
    WHEN 'Finance' THEN ARRAY['payroll:manage', 'payroll:finalize', 'cash_advance:read', 'salary:manage', 'approval:pool_cash_advance']
    WHEN 'Pembinaan/Monev' THEN ARRAY['emonev:manage', 'warning:manage']
    WHEN 'Presensi & Cuti' THEN ARRAY['attendance:read', 'attendance:review', 'attendance:report', 'location:manage',
                                       'shift:manage', 'leave:read', 'approval:pool_leave']
  END
) AS k
WHERE NOT r.is_full;

-- Akun sdm yang sudah ada tetap berakses penuh.
INSERT INTO user_access_roles (user_id, role_id)
SELECT u.id, r.id FROM users u CROSS JOIN access_roles r WHERE u.role = 'sdm' AND r.is_full;

-- Akun yang tidak lagi sdm kehilangan role-nya; akun yang menjadi sdm tanpa role (perintah server, bootstrap,
-- seed) mendapat role penuh. Panel super admin langsung menimpanya dengan role yang dipilih.
CREATE FUNCTION users_sync_access_roles() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
  IF NEW.role <> 'sdm' THEN
    DELETE FROM user_access_roles WHERE user_id = NEW.id;
  ELSIF NOT EXISTS (SELECT 1 FROM user_access_roles WHERE user_id = NEW.id) THEN
    INSERT INTO user_access_roles (user_id, role_id) SELECT NEW.id, id FROM access_roles WHERE is_full;
  END IF;
  RETURN NULL;
END;
$$;

CREATE TRIGGER trg_users_access_roles AFTER INSERT OR UPDATE OF role ON users
  FOR EACH ROW EXECUTE FUNCTION users_sync_access_roles();
