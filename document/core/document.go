package core

import (
	"errors"
	"time"
)

const (
	MaxFileSize       = 50 << 20 // 50 MB (เพดานแพลน Free ของ Supabase) — ต้องตรงกับ check ใน migration
	MaxFolderName     = 80
	MaxDocumentName   = 120
	SignedURLSeconds  = 300
	PendingExpiration = 24 * time.Hour

	StatusPending = "pending"
	StatusReady   = "ready"

	projectCompleted = "completed"
	roleTeamLeader   = 2
	roleManager      = 3
)

var categories = []string{"contract", "requirement", "design", "report", "other"}

type Folder struct {
	ID            uint      `json:"id"`
	ProjectID     uint      `json:"project_id"`
	ParentID      *uint     `json:"parent_id"`
	Name          string    `json:"name"`
	CreatedBy     uint      `json:"created_by"`
	CreatedByName string    `json:"created_by_name" gorm:"->"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
}

func (Folder) TableName() string { return "document_folders" }

type Document struct {
	ID             uint      `json:"id"`
	ProjectID      uint      `json:"project_id"`
	FolderID       *uint     `json:"folder_id"`
	Name           string    `json:"name"`
	FileName       string    `json:"file_name"`
	Size           int64     `json:"size"`
	MimeType       string    `json:"mime_type"`
	Category       string    `json:"category"`
	StoragePath    string    `json:"-"`
	Status         string    `json:"-"`
	UploadedBy     uint      `json:"uploaded_by"`
	UploadedByName string    `json:"uploaded_by_name" gorm:"->"`
	UploadedAt     time.Time `json:"uploaded_at"`
	UpdatedAt      time.Time `json:"updated_at"`
}

func (Document) TableName() string { return "project_documents" }

type Listing struct {
	Folders   []Folder   `json:"folders"`
	Documents []Document `json:"documents"`
}

type UploadInput struct {
	FileName string `json:"file_name"`
	Size     int64  `json:"size"`
	MimeType string `json:"mime_type"`
	FolderID *uint  `json:"folder_id"`
	Name     string `json:"name"`
	Category string `json:"category"`
}

type UploadResponse struct {
	Document    *Document `json:"document"`
	UploadURL   string    `json:"upload_url"`
	UploadToken string    `json:"upload_token"`
	Path        string    `json:"path"` // สำหรับ supabase-js uploadToSignedUrl(path, token, file)
}

// DocumentPatch — FolderSet แยก "ไม่ส่ง folder_id" ออกจาก "ส่ง null" (= ย้ายไปชั้นบนสุด)
type DocumentPatch struct {
	Name      *string
	Category  *string
	FolderID  *uint
	FolderSet bool
}

type FolderInput struct {
	Name     string `json:"name"`
	ParentID *uint  `json:"parent_id"`
}

type FolderDeleteResult struct {
	DeletedFolders   int64 `json:"deleted_folders"`
	DeletedDocuments int64 `json:"deleted_documents"`
}

type SignedURL struct {
	URL       string `json:"url"`
	ExpiresIn int    `json:"expires_in"`
}

type Actor struct {
	UserID uint
	RoleID uint
}

func (a Actor) canEdit() bool { return a.RoleID == roleTeamLeader || a.RoleID == roleManager }

var (
	ErrProjectNotFound  = errors.New("project not found")
	ErrDocumentNotFound = errors.New("document not found")
	ErrFolderNotFound   = errors.New("folder not found")
	ErrForbidden        = errors.New("you do not have permission to perform this action")
	ErrProjectEnded     = errors.New("Project has ended")
	ErrUploadMissing    = errors.New("uploaded file not found or size does not match")
	// ErrDuplicateFolder — repository คืนเมื่อชนกับ unique index ชื่อโฟลเดอร์
	ErrDuplicateFolder = errors.New("duplicate folder name")
)

type ValidationError struct {
	Fields map[string]string
}

func (e *ValidationError) Error() string { return "validation failed" }

func fieldError(field, msg string) error {
	return &ValidationError{Fields: map[string]string{field: msg}}
}
