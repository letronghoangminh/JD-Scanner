package services

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/letronghoangminh/jd-scanner/backend/internal/db/models"
	"github.com/letronghoangminh/jd-scanner/backend/internal/llm"
	"github.com/letronghoangminh/jd-scanner/backend/internal/pdf"
	"github.com/letronghoangminh/jd-scanner/backend/internal/repository"
	"gorm.io/datatypes"
)

type ProfileInput struct {
	FullName     string         `json:"full_name"`
	Email        string         `json:"email"`
	Phone        string         `json:"phone"`
	Location     string         `json:"location"`
	LinkedInURL  string         `json:"linkedin_url"`
	GitHubURL    string         `json:"github_url"`
	BlogURL      string         `json:"blog_url"`
	LinkedInText string         `json:"linkedin_text"`
	BehavioralQA []BehavioralQA `json:"behavioral_qa"`
	BehavioralMD string         `json:"behavioral_md"`
	CVLatex      string         `json:"cv_latex"`
}

type BehavioralQA struct {
	Question string `json:"question"`
	Answer   string `json:"answer"`
}

type ProfileService struct {
	repo *repository.ProfileRepo
	llm  *llm.Client
}

func NewProfileService(repo *repository.ProfileRepo, l *llm.Client) *ProfileService {
	return &ProfileService{repo: repo, llm: l}
}

func (s *ProfileService) Get(ctx context.Context) (*models.Profile, error) {
	return s.repo.Get(ctx)
}

func (s *ProfileService) Reset(ctx context.Context) error {
	return s.repo.DeleteAll(ctx)
}

// Upsert saves the profile, regenerates the LLM self-summary, and rebuilds embedding chunks.
// linkedinPDF is optional; when present its extracted text is stored as linkedin_text.
func (s *ProfileService) Upsert(ctx context.Context, in ProfileInput, cvPDF, linkedinPDF []byte) (*models.Profile, error) {
	cvText := ""
	if len(cvPDF) > 0 {
		t, err := pdf.ExtractText(cvPDF)
		if err != nil {
			return nil, fmt.Errorf("extract cv text: %w", err)
		}
		cvText = t
	}
	linkedinText := strings.TrimSpace(in.LinkedInText)
	if len(linkedinPDF) > 0 {
		t, err := pdf.ExtractText(linkedinPDF)
		if err != nil {
			return nil, fmt.Errorf("extract linkedin pdf: %w", err)
		}
		linkedinText = strings.TrimSpace(t)
	}

	existing, _ := s.repo.Get(ctx)
	p := &models.Profile{}
	if existing != nil {
		p = existing
	} else {
		p.ID = uuid.New()
	}
	p.FullName = in.FullName
	p.Email = in.Email
	p.Phone = in.Phone
	p.Location = in.Location
	p.LinkedInURL = in.LinkedInURL
	p.GitHubURL = in.GitHubURL
	p.BlogURL = in.BlogURL
	if linkedinText != "" {
		p.LinkedInText = linkedinText
	}
	if cvPDF != nil {
		p.CVPDF = cvPDF
		p.CVText = cvText
	}
	if in.CVLatex != "" {
		p.CVLatex = in.CVLatex
	}
	p.BehavioralMD = in.BehavioralMD
	if qaJSON, err := json.Marshal(in.BehavioralQA); err == nil {
		p.BehavioralQA = datatypes.JSON(qaJSON)
	}

	source := buildSourceBlob(p, in.BehavioralQA)
	summaryPrompt, err := llm.Render("profile_summary.tmpl", map[string]any{"Source": source})
	if err == nil && strings.TrimSpace(source) != "" {
		ctxLLM, cancel := context.WithTimeout(ctx, 90*time.Second)
		summary, sErr := s.llm.Text(ctxLLM, "You are a precise summarizer.", summaryPrompt)
		cancel()
		if sErr == nil {
			p.Summary = summary
		}
	}

	if err := s.repo.Upsert(ctx, p); err != nil {
		return nil, err
	}

	// Build chunks from CV + LinkedIn + behavioral Q&A and embed in batches.
	chunks := chunkProfile(p, in.BehavioralQA)
	if len(chunks) > 0 {
		texts := make([]string, len(chunks))
		for i, c := range chunks {
			texts[i] = c.Content
		}
		ctxEmbed, cancel := context.WithTimeout(ctx, 120*time.Second)
		vecs, err := s.llm.EmbedBatch(ctxEmbed, texts)
		cancel()
		if err != nil {
			return nil, fmt.Errorf("embed chunks: %w", err)
		}
		records := make([]models.ProfileChunk, len(chunks))
		for i, c := range chunks {
			records[i] = models.ProfileChunk{
				ID:        uuid.New(),
				ProfileID: p.ID,
				Source:    c.Source,
				Content:   c.Content,
				Embedding: vecs[i],
			}
		}
		if err := s.repo.ReplaceChunks(ctx, p.ID, records); err != nil {
			return nil, err
		}
	}
	return p, nil
}

func buildSourceBlob(p *models.Profile, qa []BehavioralQA) string {
	var b strings.Builder
	if p.FullName != "" {
		fmt.Fprintf(&b, "Name: %s\n", p.FullName)
	}
	if p.Email != "" {
		fmt.Fprintf(&b, "Email: %s\n", p.Email)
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
		b.WriteString("\n--- CV TEXT ---\n")
		b.WriteString(p.CVText)
	}
	if p.LinkedInText != "" {
		b.WriteString("\n--- LINKEDIN PROFILE ---\n")
		b.WriteString(p.LinkedInText)
	}
	if p.BehavioralMD != "" {
		b.WriteString("\n--- BEHAVIORAL Q&A (markdown) ---\n")
		b.WriteString(p.BehavioralMD)
		b.WriteString("\n")
	}
	if len(qa) > 0 {
		b.WriteString("\n--- BEHAVIORAL Q&A ---\n")
		for _, q := range qa {
			fmt.Fprintf(&b, "Q: %s\nA: %s\n\n", q.Question, q.Answer)
		}
	}
	return b.String()
}

type chunkSpec struct {
	Source  string
	Content string
}

// chunkProfile produces ~600-token chunks (rough char approx) with overlap from each source.
func chunkProfile(p *models.Profile, qa []BehavioralQA) []chunkSpec {
	const chunkChars = 1800 // ~450 tokens
	const overlap = 250
	var out []chunkSpec
	if p.CVText != "" {
		out = append(out, slidingChunks(p.CVText, "cv", chunkChars, overlap)...)
	}
	if p.LinkedInText != "" {
		out = append(out, slidingChunks(p.LinkedInText, "linkedin", chunkChars, overlap)...)
	}
	if p.BehavioralMD != "" {
		out = append(out, slidingChunks(p.BehavioralMD, "behavioral", chunkChars, overlap)...)
	}
	for _, q := range qa {
		text := fmt.Sprintf("Behavioral question: %s\nAnswer: %s", q.Question, q.Answer)
		out = append(out, chunkSpec{Source: "behavioral", Content: text})
	}
	return out
}

func slidingChunks(text, source string, size, overlap int) []chunkSpec {
	text = strings.TrimSpace(text)
	if len(text) <= size {
		return []chunkSpec{{Source: source, Content: text}}
	}
	var out []chunkSpec
	for start := 0; start < len(text); start += size - overlap {
		end := start + size
		if end > len(text) {
			end = len(text)
		}
		out = append(out, chunkSpec{Source: source, Content: text[start:end]})
		if end == len(text) {
			break
		}
	}
	return out
}
