package core

import "time"

type DocumentRepository interface {
	InTx(fn func(tx DocumentRepository) error) error

	// ProjectStatus คืน ErrProjectNotFound ถ้าไม่มีหรือถูกลบ; lock=true อ่านแบบ FOR SHARE กันโปรเจกต์ถูกจบระหว่างแก้
	ProjectStatus(projectID uint, lock bool) (string, error)

	ListFolders(projectID uint) ([]Folder, error)
	FindFolder(id uint) (*Folder, error)
	CreateFolder(f *Folder) error
	RenameFolder(id uint, name string) error
	// DeleteFolder ลบโฟลเดอร์และทุกอย่างข้างใน คืน storage path ของไฟล์ที่ถูกลบ
	DeleteFolder(id uint) (res FolderDeleteResult, paths []string, err error)

	ListReadyDocuments(projectID uint) ([]Document, error)
	FindDocument(id uint) (*Document, error)
	CreateDocument(d *Document) error
	UpdateDocument(d *Document) error
	DeleteDocuments(ids []uint) error
	PendingBefore(t time.Time) ([]Document, error)
}

// Storage คือ object storage (Supabase Storage) — path เป็น key ภายใน bucket
type Storage interface {
	SignedUploadURL(path string) (url, token string, err error)
	SignedURL(path string, expiresIn int, downloadName string) (string, error)
	// ObjectSize คืน found=false ถ้าไม่มีไฟล์
	ObjectSize(path string) (size int64, found bool, err error)
	Remove(paths []string) error
}
