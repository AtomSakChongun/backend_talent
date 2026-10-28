package postgres

import (
	"context"
	"errors"
	"fmt"
	"time"

	"talent/internal/core/domain"
	"talent/internal/core/port/outbound"

	"gorm.io/gorm"
)

// UserModel is the database representation of a user. Exported so
// cmd/migrate can AutoMigrate it.
type UserModel struct {
	Id              int    `gorm:"primaryKey"`
	FirstName       string `gorm:"not null"`
	LastName        string
	Email           string `gorm:"uniqueIndex;not null"`
	Password        string `gorm:"not null"`
	JobTitle        string
	RoleId          *int       // NULL when no role, so the foreign key accepts it
	Role            *RoleModel `gorm:"foreignKey:RoleId"`
	LevelId         int
	YearExp         int
	TeamId          int
	DevelopmentGoal string
	IsActive        bool
	UpdatedAt       time.Time
	CreatedAt       time.Time
	UpdatedBy       string
	CreatedBy       string
}

func (UserModel) TableName() string { return "users" }

// RoleModel maps the master_role lookup table. It is managed outside
// cmd/migrate, so it is only read here.
type RoleModel struct {
	Id   int
	Name string
}

func (RoleModel) TableName() string { return "master_role" }

type UserRepository struct {
	db *gorm.DB
}

func NewUserRepository(db *gorm.DB) outbound.UserRepository {
	return &UserRepository{
		db: db,
	}
}

func (r *UserRepository) Save(ctx context.Context, user *domain.User) error {
	model := userFromDomain(user)
	if err := r.db.WithContext(ctx).Create(model).Error; err != nil {
		// requires gorm.Config{TranslateError: true}
		if errors.Is(err, gorm.ErrDuplicatedKey) {
			return domain.ErrEmailAlreadyExists
		}
		if errors.Is(err, gorm.ErrForeignKeyViolated) {
			return fmt.Errorf("%w: role does not exist", domain.ErrInvalidUser)
		}
		return err
	}

	// reload so DB-generated values (id, timestamps) and the role name
	// are copied back to the domain entity
	if err := r.db.WithContext(ctx).Preload("Role").First(model, model.Id).Error; err != nil {
		return err
	}
	*user = *model.toDomain()
	return nil
}

func (r *UserRepository) FindAll(ctx context.Context, page domain.PageRequest) (domain.Page[*domain.User], error) {
	result := domain.Page[*domain.User]{PageRequest: page}
	// Session makes db safe to reuse for both Count and Find
	db := r.db.WithContext(ctx).Model(&UserModel{}).Session(&gorm.Session{})

	if err := db.Count(&result.Total).Error; err != nil {
		return result, err
	}

	var models []UserModel
	if err := db.Preload("Role").Order("id").Offset(page.Offset()).Limit(page.Limit).Find(&models).Error; err != nil {
		return result, err
	}

	result.Items = make([]*domain.User, 0, len(models))
	for i := range models {
		result.Items = append(result.Items, models[i].toDomain())
	}
	return result, nil
}

func (r *UserRepository) FindById(ctx context.Context, id int) (*domain.User, error) {
	var model UserModel
	if err := r.db.WithContext(ctx).Preload("Role").First(&model, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return model.toDomain(), nil
}

func userFromDomain(u *domain.User) *UserModel {
	return &UserModel{
		Id:              u.Id,
		FirstName:       u.FirstName,
		LastName:        u.LastName,
		Email:           u.Email,
		Password:        u.Password,
		JobTitle:        u.JobTitle,
		RoleId:          nullableId(u.RoleId),
		LevelId:         u.LevelId,
		YearExp:         u.YearExp,
		TeamId:          u.TeamId,
		DevelopmentGoal: u.DevelopmentGoal,
		IsActive:        u.IsActive,
		UpdatedAt:       u.UpdatedAt,
		CreatedAt:       u.CreatedAt,
		UpdatedBy:       u.UpdatedBy,
		CreatedBy:       u.CreatedBy,
	}
}

func (m *UserModel) toDomain() *domain.User {
	var role *domain.Role
	if m.Role != nil {
		role = &domain.Role{Id: m.Role.Id, Name: m.Role.Name}
	}

	return &domain.User{
		Id:              m.Id,
		FirstName:       m.FirstName,
		LastName:        m.LastName,
		Email:           m.Email,
		Password:        m.Password,
		JobTitle:        m.JobTitle,
		RoleId:          valueOrZero(m.RoleId),
		Role:            role,
		LevelId:         m.LevelId,
		YearExp:         m.YearExp,
		TeamId:          m.TeamId,
		DevelopmentGoal: m.DevelopmentGoal,
		IsActive:        m.IsActive,
		UpdatedAt:       m.UpdatedAt,
		CreatedAt:       m.CreatedAt,
		UpdatedBy:       m.UpdatedBy,
		CreatedBy:       m.CreatedBy,
	}
}

// nullableId stores 0 ("not set") as NULL.
func nullableId(id int) *int {
	if id == 0 {
		return nil
	}
	return &id
}

func valueOrZero(id *int) int {
	if id == nil {
		return 0
	}
	return *id
}
