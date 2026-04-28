package api

import (
	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/letronghoangminh/jd-scanner/backend/internal/api/handlers"
	"github.com/letronghoangminh/jd-scanner/backend/internal/api/middleware"
)

type Deps struct {
	AuthToken string
	Profile   *handlers.ProfileHandler
	Session   *handlers.SessionHandler
	Chat      *handlers.ChatHandler
}

func NewRouter(d *Deps) *gin.Engine {
	r := gin.New()
	r.Use(gin.Recovery())
	r.Use(gin.Logger())
	r.Use(cors.New(cors.Config{
		AllowAllOrigins:  true,
		AllowMethods:     []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Authorization", "Content-Type", "Accept"},
		ExposeHeaders:    []string{"Content-Disposition"},
		AllowCredentials: false,
	}))
	r.MaxMultipartMemory = 32 << 20

	r.GET("/api/health", handlers.Health)
	auth := r.Group("/api", middleware.Auth(d.AuthToken))
	auth.POST("/auth/verify", handlers.VerifyAuth)

	auth.GET("/profile", d.Profile.Get)
	auth.POST("/profile", d.Profile.Upsert)
	auth.DELETE("/profile", d.Profile.Reset)

	auth.GET("/sessions", d.Session.List)
	auth.POST("/sessions", d.Session.Create)
	auth.GET("/sessions/:id", d.Session.Get)
	auth.DELETE("/sessions/:id", d.Session.Delete)
	auth.POST("/sessions/:id/regenerate", d.Session.Regenerate)
	auth.GET("/sessions/:id/cv.pdf", d.Session.DownloadPDF)
	auth.GET("/sessions/:id/cv.tex", d.Session.DownloadTex)
	auth.GET("/sessions/:id/cover-letter.md", d.Session.DownloadCover)
	auth.POST("/sessions/:id/interview-answer", d.Session.InterviewAnswer)

	auth.GET("/sessions/:id/chat", d.Chat.History)
	auth.POST("/sessions/:id/chat", d.Chat.Send)

	return r
}
