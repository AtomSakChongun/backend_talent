package adapters

import (
	"fmt"

	"go_talent/project/core"

	"gorm.io/gorm"
)

// Migrate สร้างตาราง + constraint + index (รันซ้ำได้) — ต้องมีตาราง users และ job_position อยู่ก่อน
func Migrate(db *gorm.DB) error {
	return db.Transaction(func(tx *gorm.DB) error {
		if err := tx.AutoMigrate(&core.Project{}, &core.ProjectSkill{}, &core.Assignment{}, &core.AssignmentLog{}); err != nil {
			return err
		}

		constraints := []struct{ table, name, def string }{
			{"projects", "fk_projects_job_position", "FOREIGN KEY (job_position_id) REFERENCES job_position(id)"},
			{"projects", "fk_projects_owner", "FOREIGN KEY (owner_id) REFERENCES users(id)"},
			{"projects", "chk_projects_team_size", "CHECK (team_size >= 1)"},
			{"projects", "chk_projects_priority", "CHECK (priority IN ('high','medium','low'))"},
			{"projects", "chk_projects_status", "CHECK (status IN ('draft','matching','staffed','completed'))"},
			{"project_skills", "fk_project_skills_project", "FOREIGN KEY (project_id) REFERENCES projects(id)"},
			{"assignments", "fk_assignments_project", "FOREIGN KEY (project_id) REFERENCES projects(id)"},
			{"assignments", "fk_assignments_user", "FOREIGN KEY (user_id) REFERENCES users(id)"},
			{"assignments", "fk_assignments_requested_by", "FOREIGN KEY (requested_by) REFERENCES users(id)"},
			{"assignments", "chk_assignments_status", "CHECK (status IN ('pending','accepted','declined','completed','cancelled'))"},
			{"assignments", "chk_assignments_match_score", "CHECK (match_score BETWEEN 0 AND 98)"},
			{"assignment_logs", "fk_assignment_logs_assignment", "FOREIGN KEY (assignment_id) REFERENCES assignments(id)"},
			{"assignment_logs", "fk_assignment_logs_changed_by", "FOREIGN KEY (changed_by) REFERENCES users(id)"},
		}
		for _, c := range constraints {
			if tx.Migrator().HasConstraint(c.table, c.name) {
				continue
			}
			if err := tx.Exec(fmt.Sprintf("ALTER TABLE %s ADD CONSTRAINT %s %s", c.table, c.name, c.def)).Error; err != nil {
				return err
			}
		}

		for _, sql := range []string{
			"CREATE UNIQUE INDEX IF NOT EXISTS uq_project_skills_name ON project_skills (project_id, lower(name))",
			"CREATE UNIQUE INDEX IF NOT EXISTS uq_assignments_active ON assignments (project_id, user_id) WHERE status IN ('pending','accepted')",
		} {
			if err := tx.Exec(sql).Error; err != nil {
				return err
			}
		}
		return nil
	})
}
