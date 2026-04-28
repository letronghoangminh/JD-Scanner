package handlers

import (
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/letronghoangminh/jd-scanner/backend/internal/repository"
	"github.com/letronghoangminh/jd-scanner/backend/internal/services"
)

type SessionHandler struct {
	svc      *services.SessionService
	sessions *repository.SessionRepo
}

func NewSessionHandler(svc *services.SessionService, sessions *repository.SessionRepo) *SessionHandler {
	return &SessionHandler{svc: svc, sessions: sessions}
}

func (h *SessionHandler) Create(c *gin.Context) {
	var in services.CreateSessionInput
	if err := c.ShouldBindJSON(&in); err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}
	sess, err := h.svc.Create(c.Request.Context(), in)
	if err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}
	c.JSON(201, sess)
}

func (h *SessionHandler) List(c *gin.Context) {
	out, err := h.sessions.List(c.Request.Context())
	if err != nil {
		c.JSON(500, gin.H{"error": err.Error()})
		return
	}
	c.JSON(200, out)
}

func (h *SessionHandler) Get(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(400, gin.H{"error": "invalid id"})
		return
	}
	sess, err := h.sessions.Get(c.Request.Context(), id)
	if err != nil {
		c.JSON(500, gin.H{"error": err.Error()})
		return
	}
	if sess == nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "not found"})
		return
	}
	c.JSON(200, sess)
}

func (h *SessionHandler) Delete(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(400, gin.H{"error": "invalid id"})
		return
	}
	if err := h.sessions.Delete(c.Request.Context(), id); err != nil {
		c.JSON(500, gin.H{"error": err.Error()})
		return
	}
	c.JSON(200, gin.H{"ok": true})
}

func (h *SessionHandler) Regenerate(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(400, gin.H{"error": "invalid id"})
		return
	}
	h.svc.Regenerate(id)
	c.JSON(202, gin.H{"ok": true})
}

// disposition returns "attachment" only when ?dl=1 is set; default is "inline" so
// browsers can render the PDF directly inside an <iframe>. The download button
// uses an <a download> attribute, which still triggers download for inline content.
func disposition(c *gin.Context, filename string) string {
	mode := "inline"
	if c.Query("dl") == "1" {
		mode = "attachment"
	}
	return fmt.Sprintf(`%s; filename="%s"`, mode, filename)
}

func (h *SessionHandler) DownloadPDF(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(400, gin.H{"error": "invalid id"})
		return
	}
	sess, err := h.sessions.Get(c.Request.Context(), id)
	if err != nil || sess == nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "not found"})
		return
	}
	if len(sess.CVPDF) == 0 {
		c.JSON(404, gin.H{"error": "pdf not generated yet"})
		return
	}
	c.Header("Content-Disposition", disposition(c, "cv.pdf"))
	c.Header("Cache-Control", "no-store")
	c.Data(200, "application/pdf", sess.CVPDF)
}

func (h *SessionHandler) DownloadTex(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(400, gin.H{"error": "invalid id"})
		return
	}
	sess, err := h.sessions.Get(c.Request.Context(), id)
	if err != nil || sess == nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "not found"})
		return
	}
	c.Header("Content-Disposition", disposition(c, "cv.tex"))
	c.Data(200, "application/x-tex", []byte(sess.CVLatex))
}

func (h *SessionHandler) DownloadCover(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(400, gin.H{"error": "invalid id"})
		return
	}
	sess, err := h.sessions.Get(c.Request.Context(), id)
	if err != nil || sess == nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "not found"})
		return
	}
	c.Header("Content-Disposition", disposition(c, "cover-letter.md"))
	c.Data(200, "text/markdown; charset=utf-8", []byte(sess.CoverLetterMD))
}

type interviewAnswerReq struct {
	Question string `json:"question"`
}

func (h *SessionHandler) InterviewAnswer(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(400, gin.H{"error": "invalid id"})
		return
	}
	var body interviewAnswerReq
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}
	answer, err := h.svc.InterviewAnswer(c.Request.Context(), id, body.Question)
	if err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}
	c.JSON(200, gin.H{"answer": answer})
}
