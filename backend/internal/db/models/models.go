package models

import (
	"time"

	"github.com/google/uuid"
	"github.com/pgvector/pgvector-go"
	"gorm.io/datatypes"
)

type Profile struct {
	ID           uuid.UUID      `gorm:"type:uuid;primary_key" json:"id"`
	FullName     string         `gorm:"column:full_name" json:"full_name"`
	Email        string         `gorm:"column:email" json:"email"`
	Phone        string         `gorm:"column:phone" json:"phone"`
	Location     string         `gorm:"column:location" json:"location"`
	LinkedInURL  string         `gorm:"column:linkedin_url" json:"linkedin_url"`
	GitHubURL    string         `gorm:"column:github_url" json:"github_url"`
	BlogURL      string         `gorm:"column:blog_url" json:"blog_url"`
	CVPDF        []byte         `gorm:"column:cv_pdf;type:bytea" json:"-"`
	CVText       string         `gorm:"column:cv_text;type:text" json:"cv_text,omitempty"`
	CVLatex      string         `gorm:"column:cv_latex;type:text" json:"cv_latex,omitempty"`
	LinkedInText string         `gorm:"column:linkedin_text;type:text" json:"linkedin_text"`
	BehavioralQA datatypes.JSON `gorm:"column:behavioral_qa;type:jsonb" json:"behavioral_qa"`
	BehavioralMD string         `gorm:"column:behavioral_md;type:text" json:"behavioral_md"`
	Summary      string         `gorm:"column:summary;type:text" json:"summary"`
	CreatedAt    time.Time      `gorm:"column:created_at" json:"created_at"`
	UpdatedAt    time.Time      `gorm:"column:updated_at" json:"updated_at"`
}

type ProfileChunk struct {
	ID        uuid.UUID       `gorm:"type:uuid;primary_key" json:"id"`
	ProfileID uuid.UUID       `gorm:"type:uuid;index" json:"profile_id"`
	Source    string          `json:"source"`
	Content   string          `gorm:"type:text" json:"content"`
	Embedding pgvector.Vector `gorm:"type:vector(1536)" json:"-"`
	CreatedAt time.Time       `json:"created_at"`
}

type Session struct {
	ID                 uuid.UUID      `gorm:"type:uuid;primary_key" json:"id"`
	Title              string         `gorm:"column:title" json:"title"`
	JDSource           string         `gorm:"column:jd_source" json:"jd_source"`
	JDURL              string         `gorm:"column:jd_url" json:"jd_url"`
	JDRawText          string         `gorm:"column:jd_raw_text;type:text" json:"jd_raw_text"`
	JDParsed           datatypes.JSON `gorm:"column:jd_parsed;type:jsonb" json:"jd_parsed"`
	JDSummaryMD        string         `gorm:"column:jd_summary_md;type:text" json:"jd_summary_md"`
	CVLatex            string         `gorm:"column:cv_latex;type:text" json:"cv_latex"`
	CVPDF              []byte         `gorm:"column:cv_pdf;type:bytea" json:"-"`
	CoverLetterMD      string         `gorm:"column:cover_letter_md;type:text" json:"cover_letter_md"`
	InterviewQuestions datatypes.JSON `gorm:"column:interview_questions;type:jsonb" json:"interview_questions"`
	MatchScore         int            `gorm:"column:match_score" json:"match_score"`
	MatchAnalysis      datatypes.JSON `gorm:"column:match_analysis;type:jsonb" json:"match_analysis"`
	Status             string         `gorm:"column:status;index" json:"status"`
	Error              string         `gorm:"column:error;type:text" json:"error,omitempty"`
	CreatedAt          time.Time      `gorm:"column:created_at" json:"created_at"`
	UpdatedAt          time.Time      `gorm:"column:updated_at" json:"updated_at"`
}

type ChatMessage struct {
	ID        uuid.UUID `gorm:"type:uuid;primary_key" json:"id"`
	SessionID uuid.UUID `gorm:"type:uuid;index" json:"session_id"`
	Role      string    `json:"role"`
	Content   string    `gorm:"type:text" json:"content"`
	CreatedAt time.Time `json:"created_at"`
}
