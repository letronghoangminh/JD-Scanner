package repository

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/letronghoangminh/jd-scanner/backend/internal/db/models"
	"github.com/pgvector/pgvector-go"
	"gorm.io/gorm"
)

type ProfileRepo struct{ DB *gorm.DB }

func NewProfileRepo(db *gorm.DB) *ProfileRepo { return &ProfileRepo{DB: db} }

// Get returns the singleton profile (or ErrNotFound).
func (r *ProfileRepo) Get(ctx context.Context) (*models.Profile, error) {
	var p models.Profile
	err := r.DB.WithContext(ctx).Order("created_at DESC").First(&p).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	return &p, err
}

func (r *ProfileRepo) Upsert(ctx context.Context, p *models.Profile) error {
	if p.ID == uuid.Nil {
		p.ID = uuid.New()
	}
	return r.DB.WithContext(ctx).Save(p).Error
}

func (r *ProfileRepo) DeleteAll(ctx context.Context) error {
	return r.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Exec("DELETE FROM chat_messages").Error; err != nil {
			return err
		}
		if err := tx.Exec("DELETE FROM sessions").Error; err != nil {
			return err
		}
		if err := tx.Exec("DELETE FROM profile_chunks").Error; err != nil {
			return err
		}
		return tx.Exec("DELETE FROM profiles").Error
	})
}

func (r *ProfileRepo) ReplaceChunks(ctx context.Context, profileID uuid.UUID, chunks []models.ProfileChunk) error {
	return r.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("profile_id = ?", profileID).Delete(&models.ProfileChunk{}).Error; err != nil {
			return err
		}
		if len(chunks) == 0 {
			return nil
		}
		return tx.CreateInBatches(chunks, 100).Error
	})
}

func (r *ProfileRepo) CountChunks(ctx context.Context, profileID uuid.UUID) (int64, error) {
	var n int64
	err := r.DB.WithContext(ctx).Model(&models.ProfileChunk{}).Where("profile_id = ?", profileID).Count(&n).Error
	return n, err
}

// SearchChunks returns the top-K chunks ranked by cosine similarity to the query embedding.
func (r *ProfileRepo) SearchChunks(ctx context.Context, profileID uuid.UUID, query pgvector.Vector, k int) ([]models.ProfileChunk, error) {
	var chunks []models.ProfileChunk
	err := r.DB.WithContext(ctx).
		Where("profile_id = ?", profileID).
		Order(gorm.Expr("embedding <=> ?", query)).
		Limit(k).
		Find(&chunks).Error
	return chunks, err
}
