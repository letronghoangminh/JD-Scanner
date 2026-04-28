package handlers

import (
	"fmt"
	"io"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/letronghoangminh/jd-scanner/backend/internal/services"
)

type ChatHandler struct {
	svc *services.ChatService
}

func NewChatHandler(svc *services.ChatService) *ChatHandler {
	return &ChatHandler{svc: svc}
}

func (h *ChatHandler) History(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(400, gin.H{"error": "invalid id"})
		return
	}
	msgs, err := h.svc.History(c.Request.Context(), id)
	if err != nil {
		c.JSON(500, gin.H{"error": err.Error()})
		return
	}
	c.JSON(200, msgs)
}

type chatReq struct {
	Message string `json:"message"`
}

// Send streams the assistant response as SSE: lines beginning with `data: ...\n\n`.
func (h *ChatHandler) Send(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(400, gin.H{"error": "invalid id"})
		return
	}
	var body chatReq
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}

	c.Writer.Header().Set("Content-Type", "text/event-stream")
	c.Writer.Header().Set("Cache-Control", "no-cache")
	c.Writer.Header().Set("Connection", "keep-alive")
	c.Writer.Header().Set("X-Accel-Buffering", "no")
	c.Writer.WriteHeader(200)

	flusher, ok := c.Writer.(http.Flusher)
	if !ok {
		c.JSON(500, gin.H{"error": "stream unsupported"})
		return
	}
	flusher.Flush()

	streamErr := h.svc.Stream(c.Request.Context(), id, body.Message, func(delta string) error {
		if _, err := io.WriteString(c.Writer, "data: "+jsonEscape(delta)+"\n\n"); err != nil {
			return err
		}
		flusher.Flush()
		return nil
	})
	if streamErr != nil {
		fmt.Fprintf(c.Writer, "event: error\ndata: %s\n\n", jsonEscape(streamErr.Error()))
		flusher.Flush()
		return
	}
	io.WriteString(c.Writer, "event: done\ndata: {}\n\n")
	flusher.Flush()
}

// jsonEscape produces a JSON-safe single-line string that survives SSE framing.
func jsonEscape(s string) string {
	out := make([]byte, 0, len(s)+2)
	out = append(out, '"')
	for _, r := range s {
		switch r {
		case '"':
			out = append(out, '\\', '"')
		case '\\':
			out = append(out, '\\', '\\')
		case '\n':
			out = append(out, '\\', 'n')
		case '\r':
			out = append(out, '\\', 'r')
		case '\t':
			out = append(out, '\\', 't')
		default:
			if r < 0x20 {
				out = append(out, []byte(fmt.Sprintf("\\u%04x", r))...)
			} else {
				out = append(out, []byte(string(r))...)
			}
		}
	}
	out = append(out, '"')
	return string(out)
}
