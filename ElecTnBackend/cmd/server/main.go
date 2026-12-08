package main

import (
	"errors"
	"log"
	"os"

	"elect-tn-backend/internal/app"
	"elect-tn-backend/internal/config"
	"elect-tn-backend/internal/database"
	maillib "elect-tn-backend/internal/mail"
	"elect-tn-backend/internal/services"

	"github.com/joho/godotenv"
)

func main() {
	if err := godotenv.Load(); err != nil && !errors.Is(err, os.ErrNotExist) {
		log.Printf("Warning: could not load .env file: %v", err)
	}

	// Load configuration
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("Failed to load configuration: %v", err)
	}

	// Initialize database
	db, err := database.NewConnection(cfg)
	if err != nil {
		log.Fatalf("Failed to initialize database: %v", err)
	}

	// Test database connection
	if err := database.Ping(db); err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	log.Println("Database connected successfully")

	// Initialize services with database connection
	electionService := services.NewElectionService(db)
	electionGroupService := services.NewElectionGroupService(db)
	userService := services.NewUserService(db)
	userGroupService := services.NewUserGroupService(db)
	voteService := services.NewVoteService(db)
	candidacyService := services.NewCandidacyService(db)
	mailer := maillib.New(maillib.Config{
		Host:       cfg.SMTPHost,
		Port:       cfg.SMTPPort,
		Username:   cfg.SMTPUsername,
		Password:   cfg.SMTPPassword,
		From:       cfg.SMTPFrom,
		Encryption: cfg.SMTPEncryption,
	})
	announcementService := services.NewAnnouncementService(db, mailer, cfg.AppURL, cfg.MailLocation)

	// Create server instance
	srv, err := app.NewServer(
		electionService,
		electionGroupService,
		userService,
		userGroupService,
		voteService,
		candidacyService,
		announcementService,
		cfg,
		db,
	)
	if err != nil {
		log.Fatalf("Failed to create server: %v", err)
	}

	// Start server
	if err := srv.Start(); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}
