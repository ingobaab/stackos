package api

import (
	"database/sql"

	"github.com/stackos/stackos/backend/internal/auth"
	"github.com/stackos/stackos/backend/internal/config"
	"github.com/stackos/stackos/backend/internal/settings"
	"github.com/stackos/stackos/backend/internal/store"
	genapi "github.com/stackos/stackos/backend/gen/api"
)

// Handler implements the oapi-codegen strict server interface.
type Handler struct {
	db       *sql.DB
	cfg      config.Config
	auth     *auth.Service
	settings *settings.Service
}

func NewHandler(db *sql.DB, cfg config.Config) *Handler {
	return &Handler{
		db:       db,
		cfg:      cfg,
		auth:     auth.NewService(db, cfg),
		settings: settings.NewService(db),
	}
}

func mapUser(u store.User) genapi.User {
	var name *string
	if u.Name.Valid {
		name = &u.Name.String
	}
	return genapi.User{
		Id:    auth.UserUUIDFromString(u.ID),
		Email: u.Email,
		Name:  name,
		Role:  genapi.UserRole(u.Role),
	}
}
