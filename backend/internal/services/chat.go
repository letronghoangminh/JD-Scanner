package services

import (
	"context"
	"errors"
	"strings"

	"github.com/google/uuid"
	"github.com/letronghoangminh/jd-scanner/backend/internal/db/models"
	"github.com/letronghoangminh/jd-scanner/backend/internal/llm"
	"github.com/letronghoangminh/jd-scanner/backend/internal/repository"
	openai "github.com/sashabaranov/go-openai"
)

type ChatService struct {
	sessions *repository.SessionRepo
	profiles *repository.ProfileRepo
	chats    *repository.ChatRepo
	llm      *llm.Client
}

func NewChatService(
	s *repository.SessionRepo,
	p *repository.ProfileRepo,
	c *repository.ChatRepo,
	l *llm.Client,
) *ChatService {
	return &ChatService{sessions: s, profiles: p, chats: c, llm: l}
}

func (s *ChatService) History(ctx context.Context, sessionID uuid.UUID) ([]models.ChatMessage, error) {
	return s.chats.List(ctx, sessionID)
}

// Stream sends a user turn and streams the assistant response. The callback fires
// with each token delta. Both turns are persisted (assistant after stream ends).
func (s *ChatService) Stream(ctx context.Context, sessionID uuid.UUID, userMsg string, onDelta func(string) error) error {
	if strings.TrimSpace(userMsg) == "" {
		return errors.New("empty message")
	}
	sess, err := s.sessions.Get(ctx, sessionID)
	if err != nil || sess == nil {
		return errors.New("session not found")
	}
	prof, err := s.profiles.Get(ctx)
	if err != nil || prof == nil {
		return errors.New("profile missing")
	}

	// Save user turn before streaming.
	if _, err := s.chats.Append(ctx, sessionID, "user", userMsg); err != nil {
		return err
	}

	// RAG: embed the question, retrieve top-K chunks for grounding.
	var retrieved string
	if vec, err := s.llm.Embed(ctx, userMsg); err == nil {
		chunks, err := s.profiles.SearchChunks(ctx, prof.ID, vec, 8)
		if err == nil {
			var b strings.Builder
			for _, c := range chunks {
				b.WriteString("[")
				b.WriteString(c.Source)
				b.WriteString("] ")
				b.WriteString(c.Content)
				b.WriteString("\n\n")
			}
			retrieved = b.String()
		}
	}

	system, err := llm.Render("chat_system.tmpl", map[string]any{
		"Name":      prof.FullName,
		"Profile":   profileLite(prof),
		"JDSummary": sess.JDSummaryMD,
		"Retrieved": retrieved,
	})
	if err != nil {
		return err
	}

	history, err := s.chats.List(ctx, sessionID)
	if err != nil {
		return err
	}
	messages := []openai.ChatCompletionMessage{{Role: openai.ChatMessageRoleSystem, Content: system}}
	for _, m := range history {
		role := openai.ChatMessageRoleUser
		if m.Role == "assistant" {
			role = openai.ChatMessageRoleAssistant
		}
		messages = append(messages, openai.ChatCompletionMessage{Role: role, Content: m.Content})
	}

	var assembled strings.Builder
	err = s.llm.Stream(ctx, messages, func(delta string) error {
		assembled.WriteString(delta)
		return onDelta(delta)
	})
	if err != nil {
		return err
	}
	if assembled.Len() > 0 {
		_, _ = s.chats.Append(ctx, sessionID, "assistant", assembled.String())
	}
	return nil
}

func profileLite(p *models.Profile) string {
	var b strings.Builder
	if p.Summary != "" {
		b.WriteString("Summary: ")
		b.WriteString(p.Summary)
		b.WriteString("\n\n")
	}
	if p.CVText != "" {
		b.WriteString("CV:\n")
		b.WriteString(truncate(p.CVText, 4000))
		b.WriteString("\n\n")
	}
	if p.LinkedInText != "" {
		b.WriteString("LinkedIn:\n")
		b.WriteString(truncate(p.LinkedInText, 3000))
	}
	return b.String()
}
