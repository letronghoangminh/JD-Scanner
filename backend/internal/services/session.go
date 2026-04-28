package services

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/letronghoangminh/jd-scanner/backend/internal/db/models"
	"github.com/letronghoangminh/jd-scanner/backend/internal/llm"
	"github.com/letronghoangminh/jd-scanner/backend/internal/pdf"
	"github.com/letronghoangminh/jd-scanner/backend/internal/repository"
	"gorm.io/datatypes"
)

const (
	StatusPending    = "pending"
	StatusGenerating = "generating"
	StatusReady      = "ready"
	StatusFailed     = "failed"
)

type SessionService struct {
	sessions *repository.SessionRepo
	profiles *repository.ProfileRepo
	jd       *JDService
	llm      *llm.Client
}

func NewSessionService(s *repository.SessionRepo, p *repository.ProfileRepo, j *JDService, l *llm.Client) *SessionService {
	return &SessionService{sessions: s, profiles: p, jd: j, llm: l}
}

type CreateSessionInput struct {
	Source  string `json:"source"` // "text" | "url"
	Content string `json:"content"`
}

// Create persists a new session row in `pending` state and returns it.
// Generation runs in the background.
func (s *SessionService) Create(ctx context.Context, in CreateSessionInput) (*models.Session, error) {
	if s.profilePresent(ctx) == false {
		return nil, errors.New("profile not set up — complete the setup wizard first")
	}
	if in.Source != "text" && in.Source != "url" {
		return nil, errors.New("source must be 'text' or 'url'")
	}
	if strings.TrimSpace(in.Content) == "" {
		return nil, errors.New("content is required")
	}
	sess := &models.Session{
		ID:       uuid.New(),
		Title:    "Pending…",
		JDSource: in.Source,
		Status:   StatusPending,
	}
	if in.Source == "url" {
		sess.JDURL = in.Content
	} else {
		sess.JDRawText = in.Content
	}
	if err := s.sessions.Create(ctx, sess); err != nil {
		return nil, err
	}
	go s.generate(sess.ID)
	return sess, nil
}

func (s *SessionService) profilePresent(ctx context.Context) bool {
	p, err := s.profiles.Get(ctx)
	return err == nil && p != nil && p.ID != uuid.Nil
}

// Regenerate re-runs the full generation flow.
func (s *SessionService) Regenerate(id uuid.UUID) {
	go s.generate(id)
}

// InterviewAnswer generates a first-person answer for a single interview question
// using the candidate's profile (RAG over chunks) plus the JD context.
func (s *SessionService) InterviewAnswer(ctx context.Context, sessionID uuid.UUID, question string) (string, error) {
	question = strings.TrimSpace(question)
	if question == "" {
		return "", errors.New("question is required")
	}
	sess, err := s.sessions.Get(ctx, sessionID)
	if err != nil || sess == nil {
		return "", errors.New("session not found")
	}
	if sess.Status != StatusReady {
		return "", errors.New("session is not ready yet")
	}
	prof, err := s.profiles.Get(ctx)
	if err != nil || prof == nil {
		return "", errors.New("profile missing")
	}
	// RAG over question + JD-summary text.
	queryText := question + "\n\n" + sess.JDSummaryMD
	vec, err := s.llm.Embed(ctx, queryText)
	if err != nil {
		return "", fmt.Errorf("embed question: %w", err)
	}
	chunks, err := s.profiles.SearchChunks(ctx, prof.ID, vec, 8)
	if err != nil {
		return "", fmt.Errorf("retrieve chunks: %w", err)
	}
	profileBlob := buildProfileBlob(prof, chunks)
	parsedJSON := ""
	if len(sess.JDParsed) > 0 {
		parsedJSON = string(sess.JDParsed)
	}
	return answerInterviewQuestion(ctx, s.llm, question, profileBlob, parsedJSON)
}

// generate orchestrates JD ingestion → tailored CV → cover letter → interview Q's.
func (s *SessionService) generate(id uuid.UUID) {
	ctx, cancel := context.WithTimeout(context.Background(), 8*time.Minute)
	defer cancel()

	if err := s.sessions.Patch(ctx, id, map[string]any{"status": StatusGenerating, "error": ""}); err != nil {
		log.Printf("session %s: patch generating: %v", id, err)
		return
	}

	sess, err := s.sessions.Get(ctx, id)
	if err != nil || sess == nil {
		s.failSession(ctx, id, fmt.Errorf("session not found: %v", err))
		return
	}
	prof, err := s.profiles.Get(ctx)
	if err != nil || prof == nil {
		s.failSession(ctx, id, errors.New("profile missing"))
		return
	}

	rawJD := sess.JDRawText
	if sess.JDSource == "url" {
		text, err := s.jd.FetchURL(ctx, sess.JDURL)
		if err != nil {
			s.failSession(ctx, id, err)
			return
		}
		rawJD = text
		sess.JDRawText = text
	}
	if strings.TrimSpace(rawJD) == "" {
		s.failSession(ctx, id, errors.New("no JD content"))
		return
	}

	parsed, parsedJSON, err := s.jd.Parse(ctx, rawJD)
	if err != nil {
		s.failSession(ctx, id, fmt.Errorf("parse jd: %w", err))
		return
	}

	title, _ := s.jd.Title(ctx, parsedJSON)
	if title == "" {
		title = fmt.Sprintf("%s — %s", parsed.Role, parsed.Company)
	}

	summary, err := s.jd.Summary(ctx, parsedJSON, rawJD)
	if err != nil {
		s.failSession(ctx, id, fmt.Errorf("summary: %w", err))
		return
	}

	// Retrieve relevant profile chunks via embedding similarity.
	queryVec, err := s.llm.Embed(ctx, rawJD)
	if err != nil {
		s.failSession(ctx, id, fmt.Errorf("embed jd: %w", err))
		return
	}
	chunks, err := s.profiles.SearchChunks(ctx, prof.ID, queryVec, 12)
	if err != nil {
		s.failSession(ctx, id, fmt.Errorf("retrieve chunks: %w", err))
		return
	}

	profileBlob := buildProfileBlob(prof, chunks)

	// CV tailoring → JSON → LaTeX → PDF.
	cvJSON, err := tailorCV(ctx, s.llm, profileBlob, parsedJSON, rawJD)
	if err != nil {
		s.failSession(ctx, id, fmt.Errorf("tailor cv: %w", err))
		return
	}
	var cv pdf.CV
	if err := json.Unmarshal([]byte(cvJSON), &cv); err != nil {
		s.failSession(ctx, id, fmt.Errorf("decode tailored cv: %w (raw: %s)", err, truncate(cvJSON, 1000)))
		return
	}
	tex, err := pdf.RenderLatex(&cv)
	if err != nil {
		s.failSession(ctx, id, fmt.Errorf("render latex: %w", err))
		return
	}
	pdfBytes, err := pdf.CompilePDF(ctx, tex)
	if err != nil {
		s.failSession(ctx, id, fmt.Errorf("compile pdf: %w", err))
		return
	}

	// Cover letter.
	coverMD, err := writeCoverLetter(ctx, s.llm, profileBlob, parsedJSON)
	if err != nil {
		s.failSession(ctx, id, fmt.Errorf("cover letter: %w", err))
		return
	}

	// Interview questions.
	iqJSON, err := generateInterviewQuestions(ctx, s.llm, parsedJSON, prof.Summary)
	if err != nil {
		s.failSession(ctx, id, fmt.Errorf("interview questions: %w", err))
		return
	}

	// Match analysis (overview score + matched/missing criteria).
	maJSON, maScore, err := analyzeMatch(ctx, s.llm, profileBlob, parsedJSON, rawJD)
	if err != nil {
		log.Printf("session %s: match analysis failed (non-fatal): %v", id, err)
		maJSON = ""
		maScore = 0
	}

	updates := map[string]any{
		"title":               title,
		"jd_raw_text":         rawJD,
		"jd_parsed":           datatypes.JSON([]byte(parsedJSON)),
		"jd_summary_md":       summary,
		"cv_latex":            tex,
		"cv_pdf":              pdfBytes,
		"cover_letter_md":     coverMD,
		"interview_questions": datatypes.JSON([]byte(iqJSON)),
		"match_score":         maScore,
		"status":              StatusReady,
		"error":               "",
	}
	if maJSON != "" {
		updates["match_analysis"] = datatypes.JSON([]byte(maJSON))
	}
	if err := s.sessions.Patch(ctx, id, updates); err != nil {
		log.Printf("session %s: final patch: %v", id, err)
	}
}

func (s *SessionService) failSession(ctx context.Context, id uuid.UUID, err error) {
	log.Printf("session %s failed: %v", id, err)
	_ = s.sessions.Patch(ctx, id, map[string]any{
		"status": StatusFailed,
		"error":  err.Error(),
	})
}

func buildProfileBlob(p *models.Profile, chunks []models.ProfileChunk) string {
	var b strings.Builder
	if p.Summary != "" {
		b.WriteString("PROFILE SUMMARY:\n")
		b.WriteString(p.Summary)
		b.WriteString("\n\n")
	}
	if p.FullName != "" {
		fmt.Fprintf(&b, "Name: %s\n", p.FullName)
	}
	if p.Email != "" {
		fmt.Fprintf(&b, "Email: %s\n", p.Email)
	}
	if p.Phone != "" {
		fmt.Fprintf(&b, "Phone: %s\n", p.Phone)
	}
	if p.Location != "" {
		fmt.Fprintf(&b, "Location: %s\n", p.Location)
	}
	if p.LinkedInURL != "" {
		fmt.Fprintf(&b, "LinkedIn: %s\n", p.LinkedInURL)
	}
	if p.GitHubURL != "" {
		fmt.Fprintf(&b, "GitHub: %s\n", p.GitHubURL)
	}
	if p.BlogURL != "" {
		fmt.Fprintf(&b, "Blog: %s\n", p.BlogURL)
	}
	if p.CVText != "" {
		b.WriteString("\nCV TEXT:\n")
		b.WriteString(truncate(p.CVText, 6000))
	}
	if p.LinkedInText != "" {
		b.WriteString("\n\nLINKEDIN PROFILE:\n")
		b.WriteString(truncate(p.LinkedInText, 4000))
	}
	if p.BehavioralMD != "" {
		b.WriteString("\n\nBEHAVIORAL Q&A (first-person narratives — high-value source for bullets that demonstrate incident response, ownership, scope, and outcomes):\n")
		b.WriteString(truncate(p.BehavioralMD, 12000))
	}
	if len(chunks) > 0 {
		b.WriteString("\n\nMOST-RELEVANT EXCERPTS (RAG retrieval against the JD):\n")
		for _, c := range chunks {
			fmt.Fprintf(&b, "[%s] %s\n\n", c.Source, c.Content)
		}
	}
	return b.String()
}
