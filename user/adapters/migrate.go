package adapters

import (
	"go_talent/user/core"

	"gorm.io/gorm"
)

var employmentTypes = []string{"Full-time", "Part-time", "Contract", "Intern"}

// Migrate สร้าง master_employment + ข้อมูลตั้งต้น และเพิ่มคอลัมน์ใหม่ของ users (รันซ้ำได้)
func Migrate(db *gorm.DB) error {
	return db.Transaction(func(tx *gorm.DB) error {
		if err := tx.AutoMigrate(&core.MasterEmployment{}, &core.User{}); err != nil {
			return err
		}
		for _, name := range employmentTypes {
			if err := tx.Where(core.MasterEmployment{Name: name}).FirstOrCreate(&core.MasterEmployment{}).Error; err != nil {
				return err
			}
		}
		if tx.Migrator().HasConstraint("users", "fk_users_employment_type") {
			return nil
		}
		return tx.Exec("ALTER TABLE users ADD CONSTRAINT fk_users_employment_type FOREIGN KEY (employment_type_id) REFERENCES master_employment(id)").Error
	})
}
