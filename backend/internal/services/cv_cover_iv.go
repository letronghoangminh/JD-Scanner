package services

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/letronghoangminh/jd-scanner/backend/internal/llm"
)

func tailorCV(ctx context.Context, l *llm.Client, profile, parsedJSON, rawJD string) (string, error) {
	prompt, err := llm.Render("cv_tailor.tmpl", map[string]any{
		"Profile":  profile,
		"JDParsed": parsedJSON,
		"JDRaw":    truncate(rawJD, 4000),
	})
	if err != nil {
		return "", err
	}
	c, cancel := context.WithTimeout(ctx, 180*time.Second)
	defer cancel()
	out, err := l.JSON(c, "You produce strict JSON resume objects.", prompt)
	if err != nil {
		return "", err
	}
	// Validate it parses; bubble up the raw if not so the caller can store the error.
	var probe map[string]any
	if err := json.Unmarshal([]byte(out), &probe); err != nil {
		return "", fmt.Errorf("invalid json from cv tailor: %w", err)
	}
	return out, nil
}

func writeCoverLetter(ctx context.Context, l *llm.Client, profile, parsedJSON string) (string, error) {
	prompt, err := llm.Render("cover_letter.tmpl", map[string]any{
		"Profile":  profile,
		"JDParsed": parsedJSON,
	})
	if err != nil {
		return "", err
	}
	c, cancel := context.WithTimeout(ctx, 120*time.Second)
	defer cancel()
	out, err := l.Text(c, "You write tight, professional cover letters.", prompt)
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(out), nil
}

func generateInterviewQuestions(ctx context.Context, l *llm.Client, parsedJSON, profileSummary string) (string, error) {
	prompt, err := llm.Render("interview_questions.tmpl", map[string]any{
		"JDParsed":       parsedJSON,
		"ProfileSummary": profileSummary,
	})
	if err != nil {
		return "", err
	}
	c, cancel := context.WithTimeout(ctx, 120*time.Second)
	defer cancel()
	out, err := l.JSON(c, "You produce strict JSON.", prompt)
	if err != nil {
		return "", err
	}
	var probe map[string]any
	if err := json.Unmarshal([]byte(out), &probe); err != nil {
		return "", fmt.Errorf("invalid json from interview: %w", err)
	}
	return out, nil
}

type matchAnalysis struct {
	Score int `json:"score"`
}

func analyzeMatch(ctx context.Context, l *llm.Client, profile, parsedJSON, rawJD string) (string, int, error) {
	prompt, err := llm.Render("match_analysis.tmpl", map[string]any{
		"Profile":  profile,
		"JDParsed": parsedJSON,
		"JDRaw":    truncate(rawJD, 4000),
	})
	if err != nil {
		return "", 0, err
	}
	c, cancel := context.WithTimeout(ctx, 120*time.Second)
	defer cancel()
	out, err := l.JSON(c, "You produce strict JSON match-analysis objects.", prompt)
	if err != nil {
		return "", 0, err
	}
	var ma matchAnalysis
	if err := json.Unmarshal([]byte(out), &ma); err != nil {
		return "", 0, fmt.Errorf("invalid json from match analysis: %w", err)
	}
	if ma.Score < 0 {
		ma.Score = 0
	}
	if ma.Score > 100 {
		ma.Score = 100
	}
	return out, ma.Score, nil
}

func answerInterviewQuestion(ctx context.Context, l *llm.Client, question, profile, parsedJSON string) (string, error) {
	prompt, err := llm.Render("interview_answer.tmpl", map[string]any{
		"Question": question,
		"Profile":  profile,
		"JDParsed": parsedJSON,
	})
	if err != nil {
		return "", err
	}
	c, cancel := context.WithTimeout(ctx, 90*time.Second)
	defer cancel()
	out, err := l.Text(c, "You write tight, factual interview answers in first person.", prompt)
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(out), nil
}
