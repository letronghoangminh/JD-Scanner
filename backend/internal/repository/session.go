package repository

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/letronghoangminh/jd-scanner/backend/internal/db/models"
	"gorm.io/gorm"
)

type SessionRepo struct{ DB *gorm.DB }

func NewSessionRepo(db *gorm.DB) *SessionRepo { return &SessionRepo{DB: db} }

func (r *SessionRepo) Create(ctx context.Context, s *models.Session) error {
	if s.ID == uuid.Nil {
		s.ID = uuid.New()
	}
	return r.DB.WithContext(ctx).Create(s).Error
}

func (r *SessionRepo) Update(ctx context.Context, s *models.Session) error {
	return r.DB.WithContext(ctx).Save(s).Error
}

func (r *SessionRepo) Patch(ctx context.Context, id uuid.UUID, fields map[string]any) error {
	return r.DB.WithContext(ctx).Model(&models.Session{}).Where("id = ?", id).Updates(fields).Error
}

func (r *SessionRepo) Get(ctx context.Context, id uuid.UUID) (*models.Session, error) {
	var s models.Session
	err := r.DB.WithContext(ctx).First(&s, "id = ?", id).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	return &s, err
}

func (r *SessionRepo) List(ctx context.Context) ([]models.Session, error) {
	var ss []models.Session
	err := r.DB.WithContext(ctx).
		Select("id", "title", "jd_url", "jd_source", "status", "created_at", "updated_at", "error").
		Order("created_at DESC").
		Find(&ss).Error
	return ss, err
}

func (r *SessionRepo) Delete(ctx context.Context, id uuid.UUID) error {
	return r.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("session_id = ?", id).Delete(&models.ChatMessage{}).Error; err != nil {
			return err
		}
		return tx.Delete(&models.Session{}, "id = ?", id).Error
	})
}
