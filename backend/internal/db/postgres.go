package db

import (
	"fmt"
	"log"
	"time"

	"github.com/letronghoangminh/jd-scanner/backend/internal/config"
	"github.com/letronghoangminh/jd-scanner/backend/internal/db/models"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

func Open(cfg *config.Config) (*gorm.DB, error) {
	var (
		gdb *gorm.DB
		err error
	)
	for i := 0; i < 30; i++ {
		gdb, err = gorm.Open(postgres.Open(cfg.PostgresDSN()), &gorm.Config{
			Logger: logger.Default.LogMode(logger.Warn),
		})
		if err == nil {
			break
		}
		log.Printf("waiting for postgres (%d/30): %v", i+1, err)
		time.Sleep(2 * time.Second)
	}
	if err != nil {
		return nil, fmt.Errorf("connect postgres: %w", err)
	}

	if err := gdb.Exec(`CREATE EXTENSION IF NOT EXISTS vector`).Error; err != nil {
		return nil, fmt.Errorf("create vector extension: %w", err)
	}
	if err := gdb.Exec(`CREATE EXTENSION IF NOT EXISTS "uuid-ossp"`).Error; err != nil {
		return nil, fmt.Errorf("create uuid extension: %w", err)
	}

	if err := gdb.AutoMigrate(
		&models.Profile{},
		&models.ProfileChunk{},
		&models.Session{},
		&models.ChatMessage{},
	); err != nil {
		return nil, fmt.Errorf("migrate: %w", err)
	}

	// IVFFlat index for cosine similarity over the embedding column.
	// Safe to run repeatedly with IF NOT EXISTS.
	gdb.Exec(`
		CREATE INDEX IF NOT EXISTS idx_profile_chunks_embedding
		ON profile_chunks USING ivfflat (embedding vector_cosine_ops) WITH (lists = 100)
	`)

	// Sessions stuck in "pending"/"generating" before this restart are zombies —
	// their goroutine is gone. Mark them failed so the UI doesn't poll forever.
	gdb.Exec(`
		UPDATE sessions
		SET status = 'failed',
		    error  = 'server restarted before generation completed — click Retry to regenerate'
		WHERE status IN ('pending', 'generating')
	`)

	return gdb, nil
}
