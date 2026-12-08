package adapters

import "gorm.io/gorm"

// migrationSQL รันซ้ำได้ — ต้องมีตาราง projects และ users อยู่ก่อน
// RLS เปิดโดยไม่มี policy: anon/authenticated ของ Supabase อ่านตรงไม่ได้ ส่วน backend (เจ้าของตาราง) ใช้ได้ตามปกติ
const migrationSQL = `
DO $$ BEGIN
  CREATE TYPE document_category AS ENUM ('contract','requirement','design','report','other');
EXCEPTION WHEN duplicate_object THEN NULL; END $$;
DO $$ BEGIN
  CREATE TYPE document_status AS ENUM ('pending','ready');
EXCEPTION WHEN duplicate_object THEN NULL; END $$;

CREATE TABLE IF NOT EXISTS document_folders (
  id          bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
  project_id  bigint NOT NULL REFERENCES projects(id) ON DELETE CASCADE,
  parent_id   bigint REFERENCES document_folders(id) ON DELETE CASCADE,
  name        text   NOT NULL CHECK (char_length(btrim(name)) BETWEEN 1 AND 80),
  created_by  bigint NOT NULL REFERENCES users(id),
  created_at  timestamptz NOT NULL DEFAULT now(),
  updated_at  timestamptz NOT NULL DEFAULT now()
);
CREATE UNIQUE INDEX IF NOT EXISTS document_folders_unique_name
  ON document_folders (project_id, coalesce(parent_id, 0), lower(btrim(name)));
CREATE INDEX IF NOT EXISTS document_folders_parent ON document_folders (parent_id);

CREATE TABLE IF NOT EXISTS project_documents (
  id           bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
  project_id   bigint NOT NULL REFERENCES projects(id) ON DELETE CASCADE,
  folder_id    bigint REFERENCES document_folders(id) ON DELETE CASCADE,
  name         text   NOT NULL CHECK (char_length(btrim(name)) BETWEEN 1 AND 120),
  file_name    text   NOT NULL,
  size         bigint NOT NULL,
  mime_type    text   NOT NULL DEFAULT '',
  category     document_category NOT NULL DEFAULT 'other',
  storage_path text   NOT NULL UNIQUE,
  status       document_status NOT NULL DEFAULT 'pending',
  uploaded_by  bigint NOT NULL REFERENCES users(id),
  uploaded_at  timestamptz NOT NULL DEFAULT now(),
  updated_at   timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS project_documents_project_folder ON project_documents (project_id, folder_id);
CREATE INDEX IF NOT EXISTS project_documents_pending ON project_documents (uploaded_at) WHERE status = 'pending';

-- แยก check ขนาดไฟล์ออกมาเพื่อให้เปลี่ยนเพดานได้กับตารางที่มีอยู่แล้ว (ตอนนี้ 50 MB)
ALTER TABLE project_documents DROP CONSTRAINT IF EXISTS project_documents_size_check;
ALTER TABLE project_documents ADD CONSTRAINT project_documents_size_check CHECK (size > 0 AND size <= 52428800);

ALTER TABLE document_folders ENABLE ROW LEVEL SECURITY;
ALTER TABLE project_documents ENABLE ROW LEVEL SECURITY;
`

func Migrate(db *gorm.DB) error {
	return db.Transaction(func(tx *gorm.DB) error { return tx.Exec(migrationSQL).Error })
}
