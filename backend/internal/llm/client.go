package llm

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log"
	"strings"
	"time"

	"github.com/pgvector/pgvector-go"
	openai "github.com/sashabaranov/go-openai"
)

// Client wraps OpenAI with the runtime-selected chat model + embed model.
type Client struct {
	api        *openai.Client
	chatModel  string
	embedModel string
}

// fallbackChain is tried in order if the configured model is rejected at startup.
var fallbackChain = []string{"gpt-5", "gpt-4.1", "gpt-4o"}

func New(apiKey, configuredModel, embedModel string) (*Client, error) {
	api := openai.NewClient(apiKey)
	chosen, err := probeModel(api, configuredModel)
	if err != nil {
		return nil, err
	}
	log.Printf("model probe ok: %s", chosen)
	return &Client{api: api, chatModel: chosen, embedModel: embedModel}, nil
}

func (c *Client) ChatModel() string  { return c.chatModel }
func (c *Client) EmbedModel() string { return c.embedModel }

// probeModel tries the configured model, then walks the fallback chain.
func probeModel(api *openai.Client, configured string) (string, error) {
	candidates := []string{configured}
	for _, m := range fallbackChain {
		if m != configured {
			candidates = append(candidates, m)
		}
	}
	var lastErr error
	for _, m := range candidates {
		ctx, cancel := context.WithTimeout(context.Background(), 25*time.Second)
		_, err := api.CreateChatCompletion(ctx, openai.ChatCompletionRequest{
			Model: m,
			Messages: []openai.ChatCompletionMessage{
				{Role: openai.ChatMessageRoleUser, Content: "ping"},
			},
		})
		cancel()
		if err == nil {
			return m, nil
		}
		log.Printf("model %q rejected: %v", m, err)
		lastErr = err
	}
	return "", fmt.Errorf("no usable openai chat model (last error: %w)", lastErr)
}

// JSON runs a chat completion with JSON-object response format and returns the raw JSON string.
func (c *Client) JSON(ctx context.Context, system, user string) (string, error) {
	resp, err := c.api.CreateChatCompletion(ctx, openai.ChatCompletionRequest{
		Model: c.chatModel,
		ResponseFormat: &openai.ChatCompletionResponseFormat{
			Type: openai.ChatCompletionResponseFormatTypeJSONObject,
		},
		Messages: []openai.ChatCompletionMessage{
			{Role: openai.ChatMessageRoleSystem, Content: system},
			{Role: openai.ChatMessageRoleUser, Content: user},
		},
	})
	if err != nil {
		return "", err
	}
	if len(resp.Choices) == 0 {
		return "", errors.New("empty completion")
	}
	return strings.TrimSpace(resp.Choices[0].Message.Content), nil
}

// Text runs a normal chat completion and returns the text content.
func (c *Client) Text(ctx context.Context, system, user string) (string, error) {
	resp, err := c.api.CreateChatCompletion(ctx, openai.ChatCompletionRequest{
		Model: c.chatModel,
		Messages: []openai.ChatCompletionMessage{
			{Role: openai.ChatMessageRoleSystem, Content: system},
			{Role: openai.ChatMessageRoleUser, Content: user},
		},
	})
	if err != nil {
		return "", err
	}
	if len(resp.Choices) == 0 {
		return "", errors.New("empty completion")
	}
	return strings.TrimSpace(resp.Choices[0].Message.Content), nil
}

// Stream streams a chat completion. The callback receives token deltas.
func (c *Client) Stream(ctx context.Context, messages []openai.ChatCompletionMessage, onDelta func(string) error) error {
	stream, err := c.api.CreateChatCompletionStream(ctx, openai.ChatCompletionRequest{
		Model:    c.chatModel,
		Messages: messages,
		Stream:   true,
	})
	if err != nil {
		return err
	}
	defer stream.Close()
	for {
		resp, err := stream.Recv()
		if errors.Is(err, io.EOF) {
			return nil
		}
		if err != nil {
			return err
		}
		if len(resp.Choices) == 0 {
			continue
		}
		delta := resp.Choices[0].Delta.Content
		if delta == "" {
			continue
		}
		if cbErr := onDelta(delta); cbErr != nil {
			return cbErr
		}
	}
}

// Embed returns a single embedding for the given text.
func (c *Client) Embed(ctx context.Context, text string) (pgvector.Vector, error) {
	out, err := c.EmbedBatch(ctx, []string{text})
	if err != nil {
		return pgvector.Vector{}, err
	}
	return out[0], nil
}

// EmbedBatch embeds a batch of texts in one request.
func (c *Client) EmbedBatch(ctx context.Context, texts []string) ([]pgvector.Vector, error) {
	if len(texts) == 0 {
		return nil, nil
	}
	resp, err := c.api.CreateEmbeddings(ctx, openai.EmbeddingRequest{
		Model: openai.EmbeddingModel(c.embedModel),
		Input: texts,
	})
	if err != nil {
		return nil, err
	}
	out := make([]pgvector.Vector, len(resp.Data))
	for i, d := range resp.Data {
		out[i] = pgvector.NewVector(d.Embedding)
	}
	return out, nil
}
