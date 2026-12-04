package adapters

import (
	"time"

	"go_talent/user/core"

	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

// secondary adapter for GORM implementation of UserRepository
type GormUserRepository struct {
	db *gorm.DB
}

func NewGormUserRepository(db *gorm.DB) core.UserRepository {
	return &GormUserRepository{
		db: db,
	}
}

// CreateUSer saves a new user to the database using GORM
func (r *GormUserRepository) Save(user core.User) error {

	if user.Email == "" || user.Password == "" {
		return core.ErrInvalidCredentials
	}

	hashedPassword, err := hashPassword(user.Password)
	if err != nil {
		return err
	}
	user.Password = hashedPassword
	if err := r.checkEmployment(0, user); err != nil {
		return err
	}
	if err := r.db.Create(&user).Error; err != nil {
		return err
	}
	return nil
}

// Update แก้ไขข้อมูล user ตาม id — password ว่าง = ไม่เปลี่ยนรหัสผ่าน
func (r *GormUserRepository) Update(id uint, user core.User) error {
	updates := map[string]any{
		"email":           user.Email,
		"first_name":      user.FirstName,
		"last_name":       user.LastName,
		"role_id":         user.RoleID,
		"description":     user.Description,
		"team_leader_id":  user.TeamLeaderID,
		"level_id":        user.LevelID,
		"job_position_id": user.JobPositionID,
		"experience":      user.Experience,
	}
	if err := r.checkEmployment(id, user); err != nil {
		return err
	}
	if user.EmployeeCode != nil {
		updates["employee_code"] = *user.EmployeeCode
	}
	if user.EmploymentTypeID != nil {
		updates["employment_type_id"] = *user.EmploymentTypeID
	}
	if user.Password != "" {
		hashed, err := hashPassword(user.Password)
		if err != nil {
			return err
		}
		updates["password"] = hashed
	}

	res := r.db.Model(&core.User{}).Where("id = ?", id).Updates(updates)
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return core.ErrUserNotFound
	}
	return nil
}

// checkEmployment rejects an employee code another user already has (the unique index still guards races, as a 500)
// and an employment_type_id missing from master_employment
func (r *GormUserRepository) checkEmployment(selfID uint, user core.User) error {
	var count int64
	if user.EmployeeCode != nil {
		if err := r.db.Model(&core.User{}).Where("employee_code = ? AND id <> ?", *user.EmployeeCode, selfID).Count(&count).Error; err != nil {
			return err
		}
		if count > 0 {
			return core.ErrDuplicateEmployeeCode
		}
	}
	if user.EmploymentTypeID != nil {
		if err := r.db.Model(&core.MasterEmployment{}).Where("id = ?", *user.EmploymentTypeID).Count(&count).Error; err != nil {
			return err
		}
		if count == 0 {
			return core.ErrInvalidEmploymentType
		}
	}
	return nil
}

func hashPassword(password string) (string, error) {
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return "", err
	}
	return string(hashedPassword), nil
}

// userWithLeaderRow ใช้รับผล query แบบแบน (user + leader) ก่อนแปลงเป็น core.UserResponse
type userWithLeaderRow struct {
	ID              uint
	Email           string
	FirstName       string
	LastName        string
	RoleName        string
	LevelName       string
	JobPosition     string
	Description     string
	Experience      int
	EmployeeCode    *string
	EmploymentType  *string
	CreatedAt       time.Time
	UpdatedAt       time.Time
	LeaderID        *uint
	LeaderEmail     *string
	LeaderFirstName *string
	LeaderLastName  *string
	LeaderRoleName  *string
}

func (r *GormUserRepository) FindById(id uint) (*core.UserResponse, error) {
	var row userWithLeaderRow
	err := r.db.Table("users").
		Select(`users.id, users.email, users.first_name, users.last_name, master_role.name AS role_name,
			master_level.name AS level_name, job_position.name AS job_position,
			users.description, users.created_at, users.updated_at,users.experience,
			users.employee_code, master_employment.name AS employment_type,
			leader.id AS leader_id, leader.email AS leader_email,
			leader.first_name AS leader_first_name, leader.last_name AS leader_last_name,
			leader_role.name AS leader_role_name, leader_level.name AS leader_level_name`).
		Joins("LEFT JOIN master_role ON master_role.id = users.role_id").
		Joins("LEFT JOIN master_level ON master_level.id = users.level_id").
		Joins("LEFT JOIN job_position ON job_position.id = users.job_position_id").
		Joins("LEFT JOIN master_employment ON master_employment.id = users.employment_type_id").
		Joins("LEFT JOIN users AS leader ON leader.id = users.team_leader_id").
		Joins("LEFT JOIN master_role AS leader_role ON leader_role.id = leader.role_id").
		Joins("LEFT JOIN master_level AS leader_level ON leader_level.id = leader.level_id").
		Where("users.id = ?", id).
		Take(&row).Error
	if err != nil {
		return nil, err
	}

	user := &core.UserResponse{
		ID:             row.ID,
		Email:          row.Email,
		FirstName:      row.FirstName,
		LastName:       row.LastName,
		RoleName:       row.RoleName,
		LevelName:      row.LevelName,
		JobPosition:    row.JobPosition,
		Description:    row.Description,
		Experience:     row.Experience,
		EmployeeCode:   deref(row.EmployeeCode),
		EmploymentType: deref(row.EmploymentType),
		CreatedAt:      row.CreatedAt,
		UpdatedAt:      row.UpdatedAt,
	}
	if row.LeaderID != nil {
		user.TeamLeader = &core.TeamLeader{
			Email:     deref(row.LeaderEmail),
			FirstName: deref(row.LeaderFirstName),
			LastName:  deref(row.LeaderLastName),
			RoleName:  deref(row.LeaderRoleName),
		}
	}
	return user, nil
}

func deref(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}

func (r *GormUserRepository) FindByEmail(email string) (*core.User, error) {
	var user core.User
	if err := r.db.Where("email = ?", email).Take(&user).Error; err != nil {
		return nil, err
	}
	return &user, nil
}

func (r *GormUserRepository) GetAllUsers() ([]core.UserResponse, error) {
	var rows []userWithLeaderRow
	err := r.db.Table("users").
		Select(`users.id, users.email, users.first_name, users.last_name, master_role.name AS role_name,
			master_level.name AS level_name, job_position.name AS job_position,
			users.description, users.created_at, users.updated_at,users.experience,
			users.employee_code, master_employment.name AS employment_type,
			leader.id AS leader_id, leader.email AS leader_email,
			leader.first_name AS leader_first_name, leader.last_name AS leader_last_name,
			leader_role.name AS leader_role_name, leader_level.name AS leader_level_name`).
		Joins("LEFT JOIN master_role ON master_role.id = users.role_id").
		Joins("LEFT JOIN master_level ON master_level.id = users.level_id").
		Joins("LEFT JOIN job_position ON job_position.id = users.job_position_id").
		Joins("LEFT JOIN master_employment ON master_employment.id = users.employment_type_id").
		Joins("LEFT JOIN users AS leader ON leader.id = users.team_leader_id").
		Joins("LEFT JOIN master_role AS leader_role ON leader_role.id = leader.role_id").
		Joins("LEFT JOIN master_level AS leader_level ON leader_level.id = leader.level_id").
		Order("users.first_name, users.last_name").
		Scan(&rows).Error
	if err != nil {
		return nil, err
	}

	users := make([]core.UserResponse, len(rows))
	for i, row := range rows {
		users[i] = core.UserResponse{
			ID:             row.ID,
			Email:          row.Email,
			FirstName:      row.FirstName,
			LastName:       row.LastName,
			RoleName:       row.RoleName,
			LevelName:      row.LevelName,
			JobPosition:    row.JobPosition,
			Description:    row.Description,
			Experience:     row.Experience,
			EmployeeCode:   deref(row.EmployeeCode),
			EmploymentType: deref(row.EmploymentType),
			CreatedAt:      row.CreatedAt,
			UpdatedAt:      row.UpdatedAt,
		}
		if row.LeaderID != nil {
			users[i].TeamLeader = &core.TeamLeader{
				Email:     deref(row.LeaderEmail),
				FirstName: deref(row.LeaderFirstName),
				LastName:  deref(row.LeaderLastName),
				RoleName:  deref(row.LeaderRoleName),
			}
		}
	}

	return users, nil
}

// ResumeSkills — skill ที่ยืนยันแล้วก่อน แล้วเรียงระดับจากสูงไปต่ำ (master_proficiency id สูง = ชำนาญกว่า)
func (r *GormUserRepository) ResumeSkills(userID uint) ([]core.ResumeSkill, error) {
	skills := []core.ResumeSkill{}
	err := r.db.Table(`"skill matrix" AS sm`).
		Select("sm.name, skill_category.name AS category, master_proficiency.name AS proficiency, sm.is_verified").
		Joins("LEFT JOIN skill_category ON skill_category.id = sm.category_id").
		Joins("LEFT JOIN master_proficiency ON master_proficiency.id = sm.proficiency_id").
		Where("sm.user_id = ?", userID).
		Order("sm.is_verified DESC, sm.proficiency_id DESC NULLS LAST, sm.name").
		Scan(&skills).Error
	return skills, err
}

// ResumeProjects — เฉพาะคำเชิญที่ตอบรับ (กำลังทำ) หรือทำเสร็จแล้ว ล่าสุดก่อน
func (r *GormUserRepository) ResumeProjects(userID uint) ([]core.ResumeProject, error) {
	projects := []core.ResumeProject{}
	err := r.db.Table("assignments AS a").
		Select(`p.name, p.client, p.description, job_position.name AS job_position, a.status,
			a.responded_at AS started_at, COALESCE(a.completed_at, p.ended_at) AS ended_at`).
		Joins("JOIN projects AS p ON p.id = a.project_id AND p.deleted_at IS NULL").
		Joins("LEFT JOIN job_position ON job_position.id = p.job_position_id").
		Where("a.user_id = ? AND a.status IN ?", userID, []string{"accepted", "completed"}).
		Order("a.responded_at DESC NULLS LAST, a.id DESC").
		Scan(&projects).Error
	return projects, err
}
