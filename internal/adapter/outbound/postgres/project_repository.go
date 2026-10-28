package postgres

import (
	"context"
	"errors"
	"time"

	"talent/internal/core/domain"
	"talent/internal/core/port/outbound"

	"gorm.io/gorm"
)

// ProjectModel is the database representation of a project. Exported so
// cmd/migrate can AutoMigrate it.
type ProjectModel struct {
	Id          int    `gorm:"primaryKey"`
	Name        string `gorm:"not null"`
	Description string
	Status      string `gorm:"not null"`
	StartDate   *time.Time
	EndDate     *time.Time
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

func (ProjectModel) TableName() string { return "projects" }

type ProjectRepository struct {
	db *gorm.DB
}

func NewProjectRepository(db *gorm.DB) outbound.ProjectRepository {
	return &ProjectRepository{
		db: db,
	}
}

func (r *ProjectRepository) Save(ctx context.Context, project *domain.Project) error {
	model := projectFromDomain(project)
	if err := r.db.WithContext(ctx).Create(model).Error; err != nil {
		return err
	}

	*project = *model.toDomain()
	return nil
}

func (r *ProjectRepository) FindById(ctx context.Context, id int) (*domain.Project, error) {
	var model ProjectModel
	if err := r.db.WithContext(ctx).First(&model, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, domain.ErrProjectNotFound
		}
		return nil, err
	}
	return model.toDomain(), nil
}

func projectFromDomain(p *domain.Project) *ProjectModel {
	return &ProjectModel{
		Id:          p.Id,
		Name:        p.Name,
		Description: p.Description,
		Status:      string(p.Status),
		StartDate:   p.StartDate,
		EndDate:     p.EndDate,
		CreatedAt:   p.CreatedAt,
		UpdatedAt:   p.UpdatedAt,
	}
}

func (m *ProjectModel) toDomain() *domain.Project {
	return &domain.Project{
		Id:          m.Id,
		Name:        m.Name,
		Description: m.Description,
		Status:      domain.ProjectStatus(m.Status),
		StartDate:   m.StartDate,
		EndDate:     m.EndDate,
		CreatedAt:   m.CreatedAt,
		UpdatedAt:   m.UpdatedAt,
	}
}
