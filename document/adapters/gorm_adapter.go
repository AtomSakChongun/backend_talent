package adapters

import (
	"errors"
	"time"

	"go_talent/document/core"

	"github.com/jackc/pgx/v5/pgconn"
	"gorm.io/gorm"
)

type GormDocumentRepository struct {
	db *gorm.DB
}

func NewGormDocumentRepository(db *gorm.DB) core.DocumentRepository {
	return &GormDocumentRepository{db: db}
}

func (r *GormDocumentRepository) InTx(fn func(tx core.DocumentRepository) error) error {
	return r.db.Transaction(func(tx *gorm.DB) error {
		return fn(&GormDocumentRepository{db: tx})
	})
}

func (r *GormDocumentRepository) ProjectStatus(projectID uint, lock bool) (string, error) {
	sql := "SELECT status FROM projects WHERE id = ? AND deleted_at IS NULL"
	if lock {
		sql += " FOR SHARE" // project End ใช้ FOR UPDATE จึงรอกันได้
	}
	var status []string
	if err := r.db.Raw(sql, projectID).Scan(&status).Error; err != nil {
		return "", err
	}
	if len(status) == 0 {
		return "", core.ErrProjectNotFound
	}
	return status[0], nil
}

func duplicateFolder(err error) error {
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23505" && pgErr.ConstraintName == "document_folders_unique_name" {
		return core.ErrDuplicateFolder
	}
	return err
}

func (r *GormDocumentRepository) folderQuery() *gorm.DB {
	return r.db.Table("document_folders AS f").
		Select("f.*, concat_ws(' ', u.first_name, u.last_name) AS created_by_name").
		Joins("LEFT JOIN users AS u ON u.id = f.created_by")
}

func scanFolders(q *gorm.DB) ([]core.Folder, error) {
	items := []core.Folder{}
	if err := q.Scan(&items).Error; err != nil {
		return nil, err
	}
	for i := range items {
		items[i].CreatedAt, items[i].UpdatedAt = items[i].CreatedAt.UTC(), items[i].UpdatedAt.UTC()
	}
	return items, nil
}

func (r *GormDocumentRepository) ListFolders(projectID uint) ([]core.Folder, error) {
	return scanFolders(r.folderQuery().Where("f.project_id = ?", projectID).Order("f.name, f.id"))
}

func (r *GormDocumentRepository) FindFolder(id uint) (*core.Folder, error) {
	items, err := scanFolders(r.folderQuery().Where("f.id = ?", id))
	if err != nil {
		return nil, err
	}
	if len(items) == 0 {
		return nil, core.ErrFolderNotFound
	}
	return &items[0], nil
}

func (r *GormDocumentRepository) CreateFolder(f *core.Folder) error {
	return duplicateFolder(r.db.Omit("created_at", "updated_at").Create(f).Error)
}

func (r *GormDocumentRepository) RenameFolder(id uint, name string) error {
	err := r.db.Model(&core.Folder{}).Where("id = ?", id).
		Updates(map[string]any{"name": name, "updated_at": gorm.Expr("now()")}).Error
	return duplicateFolder(err)
}

func (r *GormDocumentRepository) DeleteFolder(id uint) (core.FolderDeleteResult, []string, error) {
	var ids []uint
	err := r.db.Raw(`WITH RECURSIVE tree AS (
			SELECT id FROM document_folders WHERE id = ?
			UNION ALL
			SELECT f.id FROM document_folders f JOIN tree t ON f.parent_id = t.id
		) SELECT id FROM tree`, id).Scan(&ids).Error
	if err != nil {
		return core.FolderDeleteResult{}, nil, err
	}
	var paths []string
	if err := r.db.Model(&core.Document{}).Where("folder_id IN ?", ids).Pluck("storage_path", &paths).Error; err != nil {
		return core.FolderDeleteResult{}, nil, err
	}
	// โฟลเดอร์ย่อยและ row ของไฟล์ถูกลบด้วย ON DELETE CASCADE
	if err := r.db.Delete(&core.Folder{}, id).Error; err != nil {
		return core.FolderDeleteResult{}, nil, err
	}
	return core.FolderDeleteResult{DeletedFolders: int64(len(ids)), DeletedDocuments: int64(len(paths))}, paths, nil
}

func (r *GormDocumentRepository) documentQuery() *gorm.DB {
	return r.db.Table("project_documents AS d").
		Select("d.*, concat_ws(' ', u.first_name, u.last_name) AS uploaded_by_name").
		Joins("LEFT JOIN users AS u ON u.id = d.uploaded_by")
}

func scanDocuments(q *gorm.DB) ([]core.Document, error) {
	items := []core.Document{}
	if err := q.Scan(&items).Error; err != nil {
		return nil, err
	}
	for i := range items {
		items[i].UploadedAt, items[i].UpdatedAt = items[i].UploadedAt.UTC(), items[i].UpdatedAt.UTC()
	}
	return items, nil
}

func (r *GormDocumentRepository) ListReadyDocuments(projectID uint) ([]core.Document, error) {
	return scanDocuments(r.documentQuery().
		Where("d.project_id = ? AND d.status = ?", projectID, core.StatusReady).Order("d.name, d.id"))
}

func (r *GormDocumentRepository) FindDocument(id uint) (*core.Document, error) {
	items, err := scanDocuments(r.documentQuery().Where("d.id = ?", id))
	if err != nil {
		return nil, err
	}
	if len(items) == 0 {
		return nil, core.ErrDocumentNotFound
	}
	return &items[0], nil
}

func (r *GormDocumentRepository) CreateDocument(d *core.Document) error {
	return r.db.Omit("uploaded_at", "updated_at").Create(d).Error
}

func (r *GormDocumentRepository) UpdateDocument(d *core.Document) error {
	return r.db.Model(&core.Document{}).Where("id = ?", d.ID).Updates(map[string]any{
		"name": d.Name, "category": d.Category, "folder_id": d.FolderID,
		"status": d.Status, "storage_path": d.StoragePath, "updated_at": gorm.Expr("now()"),
	}).Error
}

func (r *GormDocumentRepository) DeleteDocuments(ids []uint) error {
	return r.db.Delete(&core.Document{}, ids).Error
}

func (r *GormDocumentRepository) PendingBefore(t time.Time) ([]core.Document, error) {
	return scanDocuments(r.documentQuery().Where("d.status = ? AND d.uploaded_at < ?", core.StatusPending, t))
}
