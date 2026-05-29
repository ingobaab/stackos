package api

import (
	"context"

	"github.com/gofiber/fiber/v2"
)

type ctxKey int

const (
	fiberCtxKey ctxKey = iota
	userIDKey
)

// WithFiberContext stores the Fiber context for cookie/header access from strict handlers.
func WithFiberContext(ctx context.Context, c *fiber.Ctx) context.Context {
	return context.WithValue(ctx, fiberCtxKey, c)
}

// FiberFromContext returns the Fiber context attached to ctx.
func FiberFromContext(ctx context.Context) (*fiber.Ctx, bool) {
	c, ok := ctx.Value(fiberCtxKey).(*fiber.Ctx)
	return c, ok
}

// WithUserID attaches the authenticated user id to ctx.
func WithUserID(ctx context.Context, userID string) context.Context {
	return context.WithValue(ctx, userIDKey, userID)
}

// UserIDFromContext returns the authenticated user id.
func UserIDFromContext(ctx context.Context) (string, bool) {
	id, ok := ctx.Value(userIDKey).(string)
	return id, ok && id != ""
}
