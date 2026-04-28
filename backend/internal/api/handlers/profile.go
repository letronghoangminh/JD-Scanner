package handlers

import (
	"encoding/json"
	"io"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/letronghoangminh/jd-scanner/backend/internal/services"
)

type ProfileHandler struct {
	svc *services.ProfileService
}

func NewProfileHandler(svc *services.ProfileService) *ProfileHandler {
	return &ProfileHandler{svc: svc}
}

func (h *ProfileHandler) Get(c *gin.Context) {
	p, err := h.svc.Get(c.Request.Context())
	if err != nil {
		c.JSON(500, gin.H{"error": err.Error()})
		return
	}
	if p == nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "profile not found"})
		return
	}
	c.JSON(200, p)
}

// Upsert accepts multipart form data (cv pdf, linkedin pdf) plus a JSON `profile` part.
func (h *ProfileHandler) Upsert(c *gin.Context) {
	var (
		input        services.ProfileInput
		cvData       []byte
		linkedinData []byte
	)

	contentType := c.GetHeader("Content-Type")
	if strings.HasPrefix(contentType, "multipart/form-data") {
		if err := c.Request.ParseMultipartForm(32 << 20); err != nil {
			c.JSON(400, gin.H{"error": "parse multipart: " + err.Error()})
			return
		}
		profileJSON := c.Request.FormValue("profile")
		if profileJSON == "" {
			c.JSON(400, gin.H{"error": "missing 'profile' form field"})
			return
		}
		if err := json.Unmarshal([]byte(profileJSON), &input); err != nil {
			c.JSON(400, gin.H{"error": "invalid 'profile' json: " + err.Error()})
			return
		}
		if file, _, err := c.Request.FormFile("cv"); err == nil {
			defer file.Close()
			b, err := io.ReadAll(file)
			if err != nil {
				c.JSON(400, gin.H{"error": "read cv: " + err.Error()})
				return
			}
			cvData = b
		}
		if file, _, err := c.Request.FormFile("linkedin_pdf"); err == nil {
			defer file.Close()
			b, err := io.ReadAll(file)
			if err != nil {
				c.JSON(400, gin.H{"error": "read linkedin pdf: " + err.Error()})
				return
			}
			linkedinData = b
		}
	} else {
		if err := c.ShouldBindJSON(&input); err != nil {
			c.JSON(400, gin.H{"error": err.Error()})
			return
		}
	}

	p, err := h.svc.Upsert(c.Request.Context(), input, cvData, linkedinData)
	if err != nil {
		c.JSON(500, gin.H{"error": err.Error()})
		return
	}
	c.JSON(200, p)
}

func (h *ProfileHandler) Reset(c *gin.Context) {
	if err := h.svc.Reset(c.Request.Context()); err != nil {
		c.JSON(500, gin.H{"error": err.Error()})
		return
	}
	c.JSON(200, gin.H{"ok": true})
}
