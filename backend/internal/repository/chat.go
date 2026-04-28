package repository

import (
	"context"

	"github.com/google/uuid"
	"github.com/letronghoangminh/jd-scanner/backend/internal/db/models"
	"gorm.io/gorm"
)

type ChatRepo struct{ DB *gorm.DB }

func NewChatRepo(db *gorm.DB) *ChatRepo { return &ChatRepo{DB: db} }

func (r *ChatRepo) Append(ctx context.Context, sessionID uuid.UUID, role, content string) (*models.ChatMessage, error) {
	m := models.ChatMessage{
		ID:        uuid.New(),
		SessionID: sessionID,
		Role:      role,
		Content:   content,
	}
	if err := r.DB.WithContext(ctx).Create(&m).Error; err != nil {
		return nil, err
	}
	return &m, nil
}

func (r *ChatRepo) List(ctx context.Context, sessionID uuid.UUID) ([]models.ChatMessage, error) {
	var ms []models.ChatMessage
	err := r.DB.WithContext(ctx).
		Where("session_id = ?", sessionID).
		Order("created_at ASC").
		Find(&ms).Error
	return ms, err
}
