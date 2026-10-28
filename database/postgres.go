package database

import (
	"errors"
	"os"

	"github.com/joho/godotenv"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func Connect() (*gorm.DB, error) {
	// load .env if present; real env vars take precedence
	_ = godotenv.Load()

	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		return nil, errors.New("DATABASE_URL is not set")
	}

	return gorm.Open(postgres.New(postgres.Config{
		DSN: dsn,
		// Supabase pooler (PgBouncer) does not support prepared statements
		PreferSimpleProtocol: true,
	}), &gorm.Config{
		// translate driver errors into gorm.ErrDuplicatedKey etc.
		TranslateError: true,
	})
}
