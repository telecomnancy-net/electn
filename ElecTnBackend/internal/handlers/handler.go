package handlers

import (
	"elect-tn-backend/internal/api"
	"elect-tn-backend/internal/auth"
	"elect-tn-backend/internal/config"
	"elect-tn-backend/internal/services"

	"gorm.io/gorm"
)

// Server implements the API ServerInterface
var _ api.ServerInterface = (*ServerHandler)(nil)

type ServerHandler struct {
	electionService      *services.ElectionService
	electionGroupService *services.ElectionGroupService
	userService          *services.UserService
	userGroupService     *services.UserGroupService
	voteService          *services.VoteService
	candidacyService     *services.CandidacyService
	announcementService  *services.AnnouncementService
	config               *config.Config
	sessionStore         *auth.SessionStore
	db                   *gorm.DB
}

// NewServer creates a new server instance
func NewServer(
	electionService *services.ElectionService,
	electionGroupService *services.ElectionGroupService,
	userService *services.UserService,
	userGroupService *services.UserGroupService,
	voteService *services.VoteService,
	candidacyService *services.CandidacyService,
	announcementService *services.AnnouncementService,
	cfg *config.Config,
	db *gorm.DB,
) *ServerHandler {
	sessionStore := auth.NewSessionStore(cfg.SessionSecret, cfg.Mode, cfg.SessionMaxAge)

	return &ServerHandler{
		electionService:      electionService,
		electionGroupService: electionGroupService,
		userService:          userService,
		userGroupService:     userGroupService,
		voteService:          voteService,
		candidacyService:     candidacyService,
		announcementService:  announcementService,
		config:               cfg,
		sessionStore:         sessionStore,
		db:                   db,
	}
}

// GetSessionStore returns the session store for authorization middleware
func (s *ServerHandler) GetSessionStore() *auth.SessionStore {
	return s.sessionStore
}
