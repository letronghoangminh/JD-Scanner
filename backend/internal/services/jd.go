package services

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/letronghoangminh/jd-scanner/backend/internal/llm"
	"github.com/letronghoangminh/jd-scanner/backend/internal/scraper"
)

type JDService struct {
	llm *llm.Client
}

func NewJDService(l *llm.Client) *JDService { return &JDService{llm: l} }

type ParsedJD struct {
	Company         string   `json:"company"`
	Role            string   `json:"role"`
	Location        string   `json:"location"`
	EmploymentType  string   `json:"employment_type"`
	Seniority       string   `json:"seniority"`
	Summary         string   `json:"summary"`
	Responsibilities []string `json:"responsibilities"`
	Requirements    []string `json:"requirements"`
	NiceToHave      []string `json:"nice_to_have"`
	Stack           []string `json:"stack"`
	Compensation    string   `json:"compensation"`
	Benefits        []string `json:"benefits"`
}

// FetchURL retrieves a JD from a URL with a friendly error if scraping is blocked.
func (s *JDService) FetchURL(ctx context.Context, url string) (string, error) {
	text, err := scraper.Fetch(ctx, url)
	if err != nil {
		return "", fmt.Errorf("could not fetch this URL — paste the JD text instead. detail: %v", err)
	}
	if len(strings.TrimSpace(text)) < 200 {
		return "", errors.New("the URL returned too little content — paste the JD text instead")
	}
	return text, nil
}

// Parse runs the LLM JD-parser prompt and returns structured data.
func (s *JDService) Parse(ctx context.Context, raw string) (*ParsedJD, string, error) {
	prompt, err := llm.Render("jd_parse.tmpl", map[string]any{"JD": truncate(raw, 12000)})
	if err != nil {
		return nil, "", err
	}
	c, cancel := context.WithTimeout(ctx, 120*time.Second)
	defer cancel()
	jsonStr, err := s.llm.JSON(c, "You are a precise JSON information extractor.", prompt)
	if err != nil {
		return nil, "", err
	}
	var parsed ParsedJD
	if err := json.Unmarshal([]byte(jsonStr), &parsed); err != nil {
		return nil, "", fmt.Errorf("parse jd json: %w (raw: %s)", err, jsonStr)
	}
	return &parsed, jsonStr, nil
}

// Summary asks the LLM to produce a CV-style markdown digest with bolded metrics.
func (s *JDService) Summary(ctx context.Context, parsedJSON, raw string) (string, error) {
	prompt, err := llm.Render("jd_summary.tmpl", map[string]any{
		"Parsed": parsedJSON,
		"Raw":    truncate(raw, 4000),
	})
	if err != nil {
		return "", err
	}
	c, cancel := context.WithTimeout(ctx, 120*time.Second)
	defer cancel()
	return s.llm.Text(c, "You write concise, well-formatted markdown.", prompt)
}

// Title generates a short session title from the parsed JSON.
func (s *JDService) Title(ctx context.Context, parsedJSON string) (string, error) {
	prompt, err := llm.Render("title.tmpl", map[string]any{"Parsed": parsedJSON})
	if err != nil {
		return "", err
	}
	c, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	t, err := s.llm.Text(c, "You write very short titles.", prompt)
	if err != nil {
		return "", err
	}
	t = strings.Trim(strings.TrimSpace(t), `"`)
	if len(t) > 100 {
		t = t[:100]
	}
	return t, nil
}

func truncate(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[:n]
}
