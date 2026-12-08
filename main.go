package main

import (
	"fmt"
	"log"
	"os"
	"strings"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/cors"
	"github.com/joho/godotenv"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"

	"go_talent/auth"
	documentAdapters "go_talent/document/adapters"
	documentCore "go_talent/document/core"
	dropdownAdapters "go_talent/dropdown/adapters"
	dropdownCore "go_talent/dropdown/core"
	projectAdapters "go_talent/project/adapters"
	projectCore "go_talent/project/core"
	skillAdapters "go_talent/skill_matrix/adapters"
	skillCore "go_talent/skill_matrix/core"
	skillRequestAdapters "go_talent/skill_request/adapters"
	skillRequestCore "go_talent/skill_request/core"
	"go_talent/user/adapters"
	"go_talent/user/core"
)

func main() {
	// โหลดค่าจากไฟล์ .env (ถ้ามี) — env ที่ตั้งไว้ในระบบจะมีลำดับความสำคัญสูงกว่า
	if err := godotenv.Load(); err != nil {
		log.Println("no .env file found, using system environment")
	}

	dsn := fmt.Sprintf(
		"host=%s user=%s password=%s dbname=%s port=%s sslmode=disable",
		os.Getenv("DB_HOST"),
		os.Getenv("DB_USER"),
		os.Getenv("DB_PASSWORD"),
		os.Getenv("DB_NAME"),
		os.Getenv("DB_PORT"),
	)

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatal("Failed to connect to the database: ", err)
	}

	// requset_skill: เพิ่มคอลัมน์ status / from_proficiency_id / to_proficiency_id / reviewed_by / reviewed_at ถ้ายังไม่มี
	if err := db.AutoMigrate(&skillRequestCore.SkillRequest{}); err != nil {
		log.Fatal("Failed to migrate database: ", err)
	}

	if err := adapters.Migrate(db); err != nil {
		log.Fatal("Failed to migrate users: ", err)
	}

	if err := projectAdapters.Migrate(db); err != nil {
		log.Fatal("Failed to migrate projects: ", err)
	}

	if err := documentAdapters.Migrate(db); err != nil {
		log.Fatal("Failed to migrate documents: ", err)
	}

	jwtSecret := os.Getenv("JWT_SECRET")
	if jwtSecret == "" {
		log.Fatal("JWT_SECRET is required")
	}
	jwtTTL := 24 * time.Hour
	if v := os.Getenv("JWT_TTL"); v != "" {
		d, err := time.ParseDuration(v)
		if err != nil {
			log.Fatal("Invalid JWT_TTL: ", err)
		}
		jwtTTL = d
	}

	userRepo := adapters.NewGormUserRepository(db)
	hasher := adapters.NewBcryptHasher()
	tokenService := adapters.NewJwtTokenService(jwtSecret, jwtTTL)
	userService := core.NewUserService(userRepo, hasher, tokenService)
	userHandler := adapters.NewHttpUserHandler(userService)

	app := fiber.New()

	corsOrigins := []string{"http://localhost:3000"}
	if v := os.Getenv("CORS_ORIGINS"); v != "" {
		corsOrigins = strings.Split(v, ",")
	}
	app.Use(cors.New(cors.Config{
		AllowOrigins: corsOrigins,
		AllowHeaders: []string{"Origin", "Content-Type", "Accept", "Authorization"},
	}))

	// middleware ตรวจ JWT ใช้ร่วมกันทุก module
	requireAuth := auth.RequireAuth(jwtSecret)

	userHandler.RegisterRoutes(app, requireAuth)

	dropdownRepo := dropdownAdapters.NewGormDropdownRepository(db)
	dropdownService := dropdownCore.NewDropdownService(dropdownRepo)
	dropdownHandler := dropdownAdapters.NewHttpDropdownHandler(dropdownService)
	dropdownHandler.RegisterRoutes(app, requireAuth)

	skillRepo := skillAdapters.NewGormSkillRepository(db)
	skillService := skillCore.NewSkillService(skillRepo)
	skillHandler := skillAdapters.NewHttpSkillHandler(skillService)
	skillHandler.RegisterRoutes(app, requireAuth)

	skillRequestRepo := skillRequestAdapters.NewGormSkillRequestRepository(db)
	skillRequestService := skillRequestCore.NewSkillRequestService(skillRequestRepo)
	skillRequestHandler := skillRequestAdapters.NewHttpSkillRequestHandler(skillRequestService)
	skillRequestHandler.RegisterRoutes(app, requireAuth)

	projectRepo := projectAdapters.NewGormProjectRepository(db)
	projectService := projectCore.NewProjectService(projectRepo)
	projectHandler := projectAdapters.NewHttpProjectHandler(projectService)
	projectHandler.RegisterRoutes(app, requireAuth)

	supabaseURL, supabaseKey := os.Getenv("SUPABASE_URL"), os.Getenv("SUPABASE_SERVICE_ROLE_KEY")
	if supabaseURL == "" || supabaseKey == "" {
		log.Fatal("SUPABASE_URL and SUPABASE_SERVICE_ROLE_KEY are required")
	}
	storage := documentAdapters.NewSupabaseStorage(supabaseURL, supabaseKey, "project-documents")
	if err := storage.EnsureBucket(); err != nil {
		log.Fatal("Failed to set up storage bucket: ", err)
	}
	documentService := documentCore.NewDocumentService(documentAdapters.NewGormDocumentRepository(db), storage)
	documentAdapters.NewHttpDocumentHandler(documentService).RegisterRoutes(app, requireAuth)
	// ลบไฟล์ที่ขออัปโหลดแล้วไม่เคย complete (pending เกิน 24 ชม.)
	go func() {
		for now := range time.Tick(time.Hour) {
			if n, err := documentService.CleanupPending(now); err != nil {
				log.Println("document cleanup:", err)
			} else if n > 0 {
				log.Println("document cleanup: removed", n, "pending uploads")
			}
		}
	}()

	port := os.Getenv("APP_PORT")
	log.Fatal(app.Listen(":" + port))
}
