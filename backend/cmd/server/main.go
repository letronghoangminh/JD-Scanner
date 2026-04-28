package main

import (
	"log"

	"github.com/letronghoangminh/jd-scanner/backend/internal/api"
	"github.com/letronghoangminh/jd-scanner/backend/internal/api/handlers"
	"github.com/letronghoangminh/jd-scanner/backend/internal/config"
	"github.com/letronghoangminh/jd-scanner/backend/internal/db"
	"github.com/letronghoangminh/jd-scanner/backend/internal/llm"
	"github.com/letronghoangminh/jd-scanner/backend/internal/repository"
	"github.com/letronghoangminh/jd-scanner/backend/internal/services"
)

func main() {
	cfg := config.Load()

	gdb, err := db.Open(cfg)
	if err != nil {
		log.Fatalf("db open: %v", err)
	}

	llmClient, err := llm.New(cfg.OpenAIKey, cfg.OpenAIModel, cfg.OpenAIEmbedModel)
	if err != nil {
		log.Fatalf("llm init: %v", err)
	}

	profileRepo := repository.NewProfileRepo(gdb)
	sessionRepo := repository.NewSessionRepo(gdb)
	chatRepo := repository.NewChatRepo(gdb)

	profileSvc := services.NewProfileService(profileRepo, llmClient)
	jdSvc := services.NewJDService(llmClient)
	sessionSvc := services.NewSessionService(sessionRepo, profileRepo, jdSvc, llmClient)
	chatSvc := services.NewChatService(sessionRepo, profileRepo, chatRepo, llmClient)

	r := api.NewRouter(&api.Deps{
		AuthToken: cfg.AuthToken,
		Profile:   handlers.NewProfileHandler(profileSvc),
		Session:   handlers.NewSessionHandler(sessionSvc, sessionRepo),
		Chat:      handlers.NewChatHandler(chatSvc),
	})

	log.Printf("listening on :%s", cfg.BackendPort)
	if err := r.Run(":" + cfg.BackendPort); err != nil {
		log.Fatal(err)
	}
}
