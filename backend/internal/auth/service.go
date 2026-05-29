package auth

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"net/mail"
	"regexp"
	"strings"
	"time"

	"github.com/google/uuid"
	openapi_types "github.com/oapi-codegen/runtime/types"

	"github.com/stackos/stackos/backend/internal/config"
	"github.com/stackos/stackos/backend/internal/store"
)

var subdomainRe = regexp.MustCompile(`^[a-z0-9]([a-z0-9-]{0,61}[a-z0-9])?$`)

type Service struct {
	db     *sql.DB
	q      *store.Queries
	cfg    config.Config
	tokens *TokenService
}

func NewService(db *sql.DB, cfg config.Config) *Service {
	return &Service{
		db:     db,
		q:      store.New(db),
		cfg:    cfg,
		tokens: NewTokenService(cfg.JWTSecret, cfg.AccessTokenTTL, cfg.RefreshTokenTTL),
	}
}

func (s *Service) Initialized(ctx context.Context) (bool, error) {
	n, err := s.q.CountUsers(ctx)
	if err != nil {
		return false, err
	}
	return n > 0, nil
}

type SetupInput struct {
	Email          string
	Password       string
	Name           string
	MainDomain     string
	PanelSubdomain string
}

type SetupResult struct {
	User     store.User
	MainDomain string
	PanelURL   string
	Tokens   TokenPair
}

func (s *Service) Setup(ctx context.Context, in SetupInput) (SetupResult, error) {
	ok, err := s.Initialized(ctx)
	if err != nil {
		return SetupResult{}, err
	}
	if ok {
		return SetupResult{}, ErrAlreadyInitialized
	}
	if err := validateSetup(in); err != nil {
		return SetupResult{}, err
	}

	hash, err := hashPassword(in.Password)
	if err != nil {
		return SetupResult{}, err
	}

	userID := uuid.New().String()
	now := time.Now().UTC().Format(time.RFC3339)
	name := sql.NullString{}
	if in.Name != "" {
		name = sql.NullString{String: in.Name, Valid: true}
	}

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return SetupResult{}, err
	}
	defer func() { _ = tx.Rollback() }()

	qtx := s.q.WithTx(tx)
	if err := qtx.CreateUser(ctx, store.CreateUserParams{
		ID:           userID,
		Email:        strings.ToLower(strings.TrimSpace(in.Email)),
		PasswordHash: hash,
		Name:         name,
		Role:         "admin",
		CreatedAt:    now,
	}); err != nil {
		return SetupResult{}, fmt.Errorf("create user: %w", err)
	}

	mainDomain := strings.ToLower(strings.TrimSpace(in.MainDomain))
	panelSub := strings.ToLower(strings.TrimSpace(in.PanelSubdomain))
	settings := map[string]string{
		"main_domain":      mainDomain,
		"panel_subdomain":  panelSub,
		"traefik_network":  "proxy",
		"cert_resolver":  "letsencrypt",
	}
	for k, v := range settings {
		if err := qtx.UpsertSetting(ctx, store.UpsertSettingParams{Key: k, Value: v}); err != nil {
			return SetupResult{}, fmt.Errorf("upsert setting %s: %w", k, err)
		}
	}

	pair, refreshHash, err := s.tokens.Issue(userID, "admin")
	if err != nil {
		return SetupResult{}, err
	}
	if err := qtx.CreateSession(ctx, store.CreateSessionParams{
		ID:               pair.SessionID,
		UserID:           userID,
		RefreshTokenHash: refreshHash,
		ExpiresAt:        pair.RefreshExpires.Format(time.RFC3339),
		CreatedAt:        now,
	}); err != nil {
		return SetupResult{}, fmt.Errorf("create session: %w", err)
	}

	if err := tx.Commit(); err != nil {
		return SetupResult{}, err
	}

	user, err := s.q.GetUserByID(ctx, userID)
	if err != nil {
		return SetupResult{}, err
	}

	panelURL := fmt.Sprintf("https://%s.%s", panelSub, mainDomain)
	return SetupResult{
		User:       user,
		MainDomain: mainDomain,
		PanelURL:   panelURL,
		Tokens:     pair,
	}, nil
}

func (s *Service) Login(ctx context.Context, email, password string) (store.User, TokenPair, error) {
	email = strings.ToLower(strings.TrimSpace(email))
	user, err := s.q.GetUserByEmail(ctx, email)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return store.User{}, TokenPair{}, ErrInvalidCredentials
		}
		return store.User{}, TokenPair{}, err
	}

	ok, err := verifyPassword(password, user.PasswordHash)
	if err != nil || !ok {
		return store.User{}, TokenPair{}, ErrInvalidCredentials
	}

	pair, refreshHash, err := s.tokens.Issue(user.ID, user.Role)
	if err != nil {
		return store.User{}, TokenPair{}, err
	}
	now := time.Now().UTC().Format(time.RFC3339)
	if err := s.q.CreateSession(ctx, store.CreateSessionParams{
		ID:               pair.SessionID,
		UserID:           user.ID,
		RefreshTokenHash: refreshHash,
		ExpiresAt:        pair.RefreshExpires.Format(time.RFC3339),
		CreatedAt:        now,
	}); err != nil {
		return store.User{}, TokenPair{}, err
	}

	return user, pair, nil
}

func (s *Service) Logout(ctx context.Context, refreshCookie string) error {
	sessionID, refreshRaw, err := ParseRefreshCookie(refreshCookie)
	if err != nil {
		return ErrUnauthorized
	}
	sess, err := s.q.GetSessionByID(ctx, sessionID)
	if err != nil {
		return ErrUnauthorized
	}
	if HashRefreshToken(refreshRaw) != sess.RefreshTokenHash {
		return ErrUnauthorized
	}
	return s.q.DeleteSession(ctx, sessionID)
}

func (s *Service) Refresh(ctx context.Context, refreshCookie string) (TokenPair, error) {
	sessionID, refreshRaw, err := ParseRefreshCookie(refreshCookie)
	if err != nil {
		return TokenPair{}, ErrUnauthorized
	}
	sess, err := s.q.GetSessionByID(ctx, sessionID)
	if err != nil {
		return TokenPair{}, ErrUnauthorized
	}
	if HashRefreshToken(refreshRaw) != sess.RefreshTokenHash {
		return TokenPair{}, ErrUnauthorized
	}

	expires, err := time.Parse(time.RFC3339, sess.ExpiresAt)
	if err != nil || time.Now().UTC().After(expires) {
		_ = s.q.DeleteSession(ctx, sessionID)
		return TokenPair{}, ErrSessionExpired
	}

	user, err := s.q.GetUserByID(ctx, sess.UserID)
	if err != nil {
		return TokenPair{}, ErrUnauthorized
	}

	pair, refreshHash, err := s.tokens.Issue(user.ID, user.Role)
	if err != nil {
		return TokenPair{}, err
	}
	pair.SessionID = sessionID

	if err := s.q.DeleteSession(ctx, sessionID); err != nil {
		return TokenPair{}, err
	}
	now := time.Now().UTC().Format(time.RFC3339)
	if err := s.q.CreateSession(ctx, store.CreateSessionParams{
		ID:               sessionID,
		UserID:           user.ID,
		RefreshTokenHash: refreshHash,
		ExpiresAt:        pair.RefreshExpires.Format(time.RFC3339),
		CreatedAt:        now,
	}); err != nil {
		return TokenPair{}, err
	}

	return pair, nil
}

func (s *Service) UserByID(ctx context.Context, userID string) (store.User, error) {
	return s.q.GetUserByID(ctx, userID)
}

type ProfileUpdate struct {
	Name            *string
	CurrentPassword *string
	NewPassword     *string
}

func (s *Service) UpdateProfile(ctx context.Context, userID string, upd ProfileUpdate) (store.User, error) {
	user, err := s.q.GetUserByID(ctx, userID)
	if err != nil {
		return store.User{}, err
	}

	if upd.NewPassword != nil {
		if upd.CurrentPassword == nil {
			return store.User{}, &ValidationError{Detail: "current_password required", Fields: map[string]string{"current_password": "required when changing password"}}
		}
		if len(*upd.NewPassword) < 12 {
			return store.User{}, &ValidationError{Detail: "password too short", Fields: map[string]string{"new_password": "minimum 12 characters"}}
		}
		ok, err := verifyPassword(*upd.CurrentPassword, user.PasswordHash)
		if err != nil || !ok {
			return store.User{}, &ValidationError{Detail: "invalid current password", Fields: map[string]string{"current_password": "incorrect"}}
		}
		hash, err := hashPassword(*upd.NewPassword)
		if err != nil {
			return store.User{}, err
		}
		// direct update via exec — add query later; use raw for now
		if _, err := s.db.ExecContext(ctx, `UPDATE users SET password_hash = ? WHERE id = ?`, hash, userID); err != nil {
			return store.User{}, err
		}
	}

	if upd.Name != nil {
		name := sql.NullString{String: *upd.Name, Valid: *upd.Name != ""}
		if _, err := s.db.ExecContext(ctx, `UPDATE users SET name = ? WHERE id = ?`, name, userID); err != nil {
			return store.User{}, err
		}
	}

	return s.q.GetUserByID(ctx, userID)
}

func validateSetup(in SetupInput) error {
	fields := map[string]string{}
	if _, err := mail.ParseAddress(in.Email); err != nil {
		fields["email"] = "invalid email address"
	}
	if len(in.Password) < 12 {
		fields["password"] = "minimum 12 characters"
	}
	if strings.TrimSpace(in.MainDomain) == "" {
		fields["main_domain"] = "required"
	}
	if !subdomainRe.MatchString(strings.TrimSpace(in.PanelSubdomain)) {
		fields["panel_subdomain"] = "invalid subdomain format"
	}
	if len(fields) > 0 {
		return &ValidationError{Detail: "validation failed", Fields: fields}
	}
	return nil
}

func UserUUIDFromString(id string) openapi_types.UUID {
	u, err := uuid.Parse(id)
	if err != nil {
		return openapi_types.UUID{}
	}
	return u
}
