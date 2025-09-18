package database

import (
	"fmt"
	"go_service/internal/models"
	"os"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func CreateDSN() string {
	return fmt.Sprintf("host=%s user=%s password=%s dbname=%s port=%s sslmode=require TimeZone=Asia/Ho_Chi_Minh",
		os.Getenv("DB_HOST"),
		os.Getenv("DB_USER"),
		os.Getenv("DB_PASS"),
		os.Getenv("DB_NAME"),
		os.Getenv("DB_PORT"), //test comment
	)
}

func Connect(dsn string) (*gorm.DB, error) {
	DB, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	// DB, err := pgx.Connect(context.Background(), os.Getenv("DATABASE_URL"))

	if err != nil {
		return nil, fmt.Errorf("failed to connect to database: %w", err)
	}

	err = DB.AutoMigrate(&models.Post{}, &models.ActivityLog{})

	if err != nil {

		return nil, fmt.Errorf("migration failed: %w", err)
	}

	// Ensure GIN index on posts.tags for efficient tag search
	// Using raw SQL because GORM does not manage array GIN index directly
	// Note: This requires the pg_trgm or default GIN for text[]
	sql := "CREATE INDEX IF NOT EXISTS idx_posts_tags_gin ON posts USING GIN (tags);"
	if err := DB.Exec(sql).Error; err != nil {
		return nil, fmt.Errorf("failed to create GIN index on posts.tags: %w", err)
	}

	return DB, nil
}
