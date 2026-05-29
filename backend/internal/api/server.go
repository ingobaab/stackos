package api

import (
	"database/sql"
	"strings"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/logger"
	"github.com/gofiber/fiber/v2/middleware/recover"
	"github.com/gofiber/fiber/v2/middleware/requestid"

	"github.com/stackos/stackos/backend/internal/auth"
	"github.com/stackos/stackos/backend/internal/config"
	genapi "github.com/stackos/stackos/backend/gen/api"
)

// Server wraps the Fiber application.
type Server struct {
	App  *fiber.App
	cfg  config.Config
	auth *auth.Service
}

// New builds the HTTP server with oapi-codegen routes.
func New(cfg config.Config, db *sql.DB) *Server {
	app := fiber.New(fiber.Config{
		AppName:      "StackOS",
		ServerHeader: "StackOS",
	})

	app.Use(recover.New())
	app.Use(requestid.New())
	app.Use(logger.New(logger.Config{
		Format: "${time} ${status} ${method} ${path} ${latency}\n",
	}))

	authSvc := auth.NewService(db, cfg)
	s := &Server{App: app, cfg: cfg, auth: authSvc}

	v1 := app.Group(cfg.APIPrefix)
	v1.Use(s.authMiddleware)

	handler := NewHandler(db, cfg)
	strict := genapi.NewStrictHandler(handler, nil)
	genapi.RegisterHandlersWithOptions(v1, strict, genapi.FiberServerOptions{
		BaseURL: "",
	})

	return s
}

func (s *Server) authMiddleware(c *fiber.Ctx) error {
	ctx := WithFiberContext(c.Context(), c)
	path := c.Path()

	if isPublicPath(c.Method(), path) {
		c.SetUserContext(ctx)
		return c.Next()
	}

	if c.Method() == fiber.MethodPost && strings.HasSuffix(path, "/auth/refresh") {
		c.SetUserContext(ctx)
		return c.Next()
	}

	userID, err := s.auth.AuthenticateAccess(c)
	if err != nil {
		c.SetUserContext(ctx)
		return c.Status(fiber.StatusUnauthorized).JSON(problemUnauthorized("Missing or invalid authentication token"))
	}

	c.SetUserContext(WithUserID(ctx, userID))
	return c.Next()
}

func isPublicPath(method, path string) bool {
	switch {
	case path == "/api/v1/health", path == "/api/v1/openapi.json", path == "/api/v1/version":
		return true
	case path == "/api/v1/auth/status", path == "/api/v1/auth/setup", path == "/api/v1/auth/login":
		return true
	case strings.HasPrefix(path, "/api/v1/catalog/"):
		return true
	default:
		return false
	}
}

// Listen starts the HTTP server.
func (s *Server) Listen() error {
	return s.App.Listen(s.cfg.Bind)
}

// Shutdown gracefully stops the server.
func (s *Server) Shutdown() error {
	return s.App.Shutdown()
}
