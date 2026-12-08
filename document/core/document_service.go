package core

import (
	"crypto/rand"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"
	"unicode/utf8"
)

type DocumentService interface {
	List(projectID uint) (*Listing, error)
	StartUpload(actor Actor, projectID uint, in UploadInput) (*UploadResponse, error)
	CompleteUpload(actor Actor, id uint) (*Document, error)
	UpdateDocument(actor Actor, id uint, in DocumentPatch) (*Document, error)
	DeleteDocument(actor Actor, id uint) error
	DocumentURL(id uint, download bool) (*SignedURL, error)

	CreateFolder(actor Actor, projectID uint, in FolderInput) (*Folder, error)
	RenameFolder(actor Actor, id uint, name string) (*Folder, error)
	DeleteFolder(actor Actor, id uint) (*FolderDeleteResult, error)

	// CleanupPending ลบไฟล์ที่ค้างสถานะ pending นานเกิน PendingExpiration
	CleanupPending(now time.Time) (int, error)
}

type documentServiceImpl struct {
	repo    DocumentRepository
	storage Storage
}

func NewDocumentService(repo DocumentRepository, storage Storage) DocumentService {
	return &documentServiceImpl{repo: repo, storage: storage}
}

const duplicateFolderMsg = "A folder with this name is already here."

// writable ตรวจว่าโปรเจกต์ยังแก้เอกสารได้ (ต้องเรียกใน transaction)
func writable(tx DocumentRepository, projectID uint) error {
	status, err := tx.ProjectStatus(projectID, true)
	if err != nil {
		return err
	}
	if status == projectCompleted {
		return ErrProjectEnded
	}
	return nil
}

// checkFolder — folder id ต้องเป็นของโปรเจกต์เดียวกัน (nil = ชั้นบนสุด)
func checkFolder(tx DocumentRepository, projectID uint, id *uint, field string) error {
	if id == nil {
		return nil
	}
	f, err := tx.FindFolder(*id)
	if errors.Is(err, ErrFolderNotFound) || (err == nil && f.ProjectID != projectID) {
		return fieldError(field, "folder not found in this project")
	}
	return err
}

func cleanName(name string, max int, fields map[string]string) string {
	name = strings.TrimSpace(name)
	if name == "" {
		fields["name"] = "name is required"
	} else if utf8.RuneCountInString(name) > max {
		fields["name"] = fmt.Sprintf("name must be at most %d characters", max)
	}
	return name
}

func validCategory(v string) bool { return slices.Contains(categories, v) }

// StorageFileName ทำชื่อไฟล์ให้ใช้เป็น storage key ได้ (Supabase รับแค่ ASCII บางตัว) — ชื่อเดิมเก็บใน file_name
func StorageFileName(name string) string {
	var b strings.Builder
	for _, r := range name {
		switch {
		case r >= 'a' && r <= 'z', r >= 'A' && r <= 'Z', r >= '0' && r <= '9', r == '.', r == '-', r == '_':
			b.WriteRune(r)
		default: // รวม / \ ตัวควบคุม และอักษรที่ไม่ใช่ ASCII
			b.WriteByte('_')
		}
	}
	s := b.String()
	for strings.Contains(s, "..") {
		s = strings.ReplaceAll(s, "..", ".")
	}
	s = strings.Trim(s, ".")
	if len(s) > 100 {
		s = s[len(s)-100:] // เก็บท้ายไว้เพื่อให้นามสกุลไฟล์ยังอยู่
	}
	if s == "" {
		return "file"
	}
	return s
}

func (s *documentServiceImpl) List(projectID uint) (*Listing, error) {
	if _, err := s.repo.ProjectStatus(projectID, false); err != nil {
		return nil, err
	}
	folders, err := s.repo.ListFolders(projectID)
	if err != nil {
		return nil, err
	}
	docs, err := s.repo.ListReadyDocuments(projectID)
	if err != nil {
		return nil, err
	}
	return &Listing{Folders: folders, Documents: docs}, nil
}

func (s *documentServiceImpl) StartUpload(actor Actor, projectID uint, in UploadInput) (*UploadResponse, error) {
	if !actor.canEdit() {
		return nil, ErrForbidden
	}
	fields := map[string]string{}
	in.Name = cleanName(in.Name, MaxDocumentName, fields)
	in.FileName = strings.TrimSpace(in.FileName)
	if in.FileName == "" {
		fields["file_name"] = "file_name is required"
	} else if utf8.RuneCountInString(in.FileName) > 255 {
		fields["file_name"] = "file_name must be at most 255 characters"
	}
	if in.Size <= 0 || in.Size > MaxFileSize {
		fields["size"] = "size must be between 1 byte and 50 MB"
	}
	if in.Category == "" {
		in.Category = "other"
	} else if !validCategory(in.Category) {
		fields["category"] = "category must be contract, requirement, design, report or other"
	}
	if len(fields) > 0 {
		return nil, &ValidationError{Fields: fields}
	}

	var resp *UploadResponse
	err := s.repo.InTx(func(tx DocumentRepository) error {
		if err := writable(tx, projectID); err != nil {
			return err
		}
		if err := checkFolder(tx, projectID, in.FolderID, "folder_id"); err != nil {
			return err
		}
		d := Document{
			ProjectID: projectID, FolderID: in.FolderID, Name: in.Name, FileName: in.FileName,
			Size: in.Size, MimeType: in.MimeType, Category: in.Category, Status: StatusPending,
			UploadedBy: actor.UserID, StoragePath: "tmp/" + rand.Text(), // path จริงต้องใช้ id ที่ได้หลัง insert
		}
		if err := tx.CreateDocument(&d); err != nil {
			return err
		}
		d.StoragePath = fmt.Sprintf("projects/%d/%d/%s", projectID, d.ID, StorageFileName(in.FileName))
		if err := tx.UpdateDocument(&d); err != nil {
			return err
		}
		url, token, err := s.storage.SignedUploadURL(d.StoragePath)
		if err != nil {
			return err
		}
		doc, err := tx.FindDocument(d.ID)
		resp = &UploadResponse{Document: doc, UploadURL: url, UploadToken: token, Path: d.StoragePath}
		return err
	})
	return resp, err
}

func (s *documentServiceImpl) CompleteUpload(actor Actor, id uint) (*Document, error) {
	if !actor.canEdit() {
		return nil, ErrForbidden
	}
	var doc *Document
	err := s.repo.InTx(func(tx DocumentRepository) error {
		d, err := tx.FindDocument(id)
		if err != nil {
			return err
		}
		if err := writable(tx, d.ProjectID); err != nil {
			return err
		}
		if d.Status == StatusPending {
			size, found, err := s.storage.ObjectSize(d.StoragePath)
			if err != nil {
				return err
			}
			if !found || size != d.Size {
				return ErrUploadMissing
			}
			d.Status = StatusReady
			if err := tx.UpdateDocument(d); err != nil {
				return err
			}
		}
		doc, err = tx.FindDocument(id)
		return err
	})
	return doc, err
}

func (s *documentServiceImpl) UpdateDocument(actor Actor, id uint, in DocumentPatch) (*Document, error) {
	if !actor.canEdit() {
		return nil, ErrForbidden
	}
	var doc *Document
	err := s.repo.InTx(func(tx DocumentRepository) error {
		d, err := tx.FindDocument(id)
		if err != nil {
			return err
		}
		if err := writable(tx, d.ProjectID); err != nil {
			return err
		}
		fields := map[string]string{}
		if in.Name != nil {
			d.Name = cleanName(*in.Name, MaxDocumentName, fields)
		}
		if in.Category != nil {
			if !validCategory(*in.Category) {
				fields["category"] = "category must be contract, requirement, design, report or other"
			}
			d.Category = *in.Category
		}
		if len(fields) > 0 {
			return &ValidationError{Fields: fields}
		}
		if in.FolderSet {
			if err := checkFolder(tx, d.ProjectID, in.FolderID, "folder_id"); err != nil {
				return err
			}
			d.FolderID = in.FolderID
		}
		if err := tx.UpdateDocument(d); err != nil {
			return err
		}
		doc, err = tx.FindDocument(id)
		return err
	})
	return doc, err
}

// DeleteDocument / DeleteFolder ลบไฟล์ใน storage ก่อน commit — ถ้าลบไฟล์ไม่สำเร็จ row ยังอยู่ครบ
func (s *documentServiceImpl) DeleteDocument(actor Actor, id uint) error {
	if !actor.canEdit() {
		return ErrForbidden
	}
	return s.repo.InTx(func(tx DocumentRepository) error {
		d, err := tx.FindDocument(id)
		if err != nil {
			return err
		}
		if err := writable(tx, d.ProjectID); err != nil {
			return err
		}
		if err := tx.DeleteDocuments([]uint{id}); err != nil {
			return err
		}
		return s.storage.Remove([]string{d.StoragePath})
	})
}

func (s *documentServiceImpl) DocumentURL(id uint, download bool) (*SignedURL, error) {
	d, err := s.repo.FindDocument(id)
	if err != nil {
		return nil, err
	}
	if d.Status != StatusReady {
		return nil, ErrDocumentNotFound
	}
	if _, err := s.repo.ProjectStatus(d.ProjectID, false); err != nil {
		return nil, err
	}
	name := ""
	if download {
		name = d.FileName
	}
	url, err := s.storage.SignedURL(d.StoragePath, SignedURLSeconds, name)
	if err != nil {
		return nil, err
	}
	return &SignedURL{URL: url, ExpiresIn: SignedURLSeconds}, nil
}

func duplicateAsField(err error) error {
	if errors.Is(err, ErrDuplicateFolder) {
		return fieldError("name", duplicateFolderMsg)
	}
	return err
}

func (s *documentServiceImpl) CreateFolder(actor Actor, projectID uint, in FolderInput) (*Folder, error) {
	if !actor.canEdit() {
		return nil, ErrForbidden
	}
	fields := map[string]string{}
	in.Name = cleanName(in.Name, MaxFolderName, fields)
	if len(fields) > 0 {
		return nil, &ValidationError{Fields: fields}
	}
	var folder *Folder
	err := s.repo.InTx(func(tx DocumentRepository) error {
		if err := writable(tx, projectID); err != nil {
			return err
		}
		if err := checkFolder(tx, projectID, in.ParentID, "parent_id"); err != nil {
			return err
		}
		f := Folder{ProjectID: projectID, ParentID: in.ParentID, Name: in.Name, CreatedBy: actor.UserID}
		if err := tx.CreateFolder(&f); err != nil {
			return duplicateAsField(err)
		}
		var err error
		folder, err = tx.FindFolder(f.ID)
		return err
	})
	return folder, err
}

func (s *documentServiceImpl) RenameFolder(actor Actor, id uint, name string) (*Folder, error) {
	if !actor.canEdit() {
		return nil, ErrForbidden
	}
	fields := map[string]string{}
	name = cleanName(name, MaxFolderName, fields)
	if len(fields) > 0 {
		return nil, &ValidationError{Fields: fields}
	}
	var folder *Folder
	err := s.repo.InTx(func(tx DocumentRepository) error {
		f, err := tx.FindFolder(id)
		if err != nil {
			return err
		}
		if err := writable(tx, f.ProjectID); err != nil {
			return err
		}
		if err := tx.RenameFolder(id, name); err != nil {
			return duplicateAsField(err)
		}
		folder, err = tx.FindFolder(id)
		return err
	})
	return folder, err
}

func (s *documentServiceImpl) DeleteFolder(actor Actor, id uint) (*FolderDeleteResult, error) {
	if !actor.canEdit() {
		return nil, ErrForbidden
	}
	var res FolderDeleteResult
	err := s.repo.InTx(func(tx DocumentRepository) error {
		f, err := tx.FindFolder(id)
		if err != nil {
			return err
		}
		if err := writable(tx, f.ProjectID); err != nil {
			return err
		}
		var paths []string
		if res, paths, err = tx.DeleteFolder(id); err != nil {
			return err
		}
		return s.storage.Remove(paths)
	})
	if err != nil {
		return nil, err
	}
	return &res, nil
}

func (s *documentServiceImpl) CleanupPending(now time.Time) (int, error) {
	docs, err := s.repo.PendingBefore(now.Add(-PendingExpiration))
	if err != nil || len(docs) == 0 {
		return 0, err
	}
	ids, paths := make([]uint, len(docs)), make([]string, len(docs))
	for i, d := range docs {
		ids[i], paths[i] = d.ID, d.StoragePath
	}
	if err := s.storage.Remove(paths); err != nil {
		return 0, err
	}
	return len(docs), s.repo.DeleteDocuments(ids)
}
