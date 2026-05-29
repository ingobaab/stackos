package api

import (
	"context"
	"errors"
	"os"

	"gopkg.in/yaml.v3"

	"github.com/stackos/stackos/backend/internal/auth"
	genapi "github.com/stackos/stackos/backend/gen/api"
)

func (h *Handler) GetHealth(ctx context.Context, _ genapi.GetHealthRequestObject) (genapi.GetHealthResponseObject, error) {
	status := genapi.Ok
	if err := h.db.PingContext(ctx); err != nil {
		status = genapi.Degraded
	}
	return genapi.GetHealth200JSONResponse{Status: status}, nil
}

func (h *Handler) GetOpenApiSpec(ctx context.Context, _ genapi.GetOpenApiSpecRequestObject) (genapi.GetOpenApiSpecResponseObject, error) {
	data, err := os.ReadFile(h.cfg.OpenAPIPath)
	if err != nil {
		return nil, err
	}
	var doc map[string]any
	if err := yaml.Unmarshal(data, &doc); err != nil {
		return nil, err
	}
	return genapi.GetOpenApiSpec200JSONResponse(doc), nil
}

func (h *Handler) GetVersion(ctx context.Context, _ genapi.GetVersionRequestObject) (genapi.GetVersionResponseObject, error) {
	v := h.cfg.Version
	return genapi.GetVersion200JSONResponse{Version: &v}, nil
}

func (h *Handler) GetAuthStatus(ctx context.Context, _ genapi.GetAuthStatusRequestObject) (genapi.GetAuthStatusResponseObject, error) {
	initialized, err := h.auth.Initialized(ctx)
	if err != nil {
		return nil, err
	}
	v := h.cfg.Version
	return genapi.GetAuthStatus200JSONResponse{
		Initialized: initialized,
		Version:     &v,
	}, nil
}

func (h *Handler) PostAuthSetup(ctx context.Context, req genapi.PostAuthSetupRequestObject) (genapi.PostAuthSetupResponseObject, error) {
	if req.Body == nil {
		return genapi.PostAuthSetup422ApplicationProblemPlusJSONResponse{
			ValidationErrorApplicationProblemPlusJSONResponse: genapi.ValidationErrorApplicationProblemPlusJSONResponse(validationProblem("missing body", "body", "required")),
		}, nil
	}
	body := req.Body
	name := ""
	if body.Name != nil {
		name = *body.Name
	}
	result, err := h.auth.Setup(ctx, auth.SetupInput{
		Email:          string(body.Email),
		Password:       body.Password,
		Name:           name,
		MainDomain:     body.MainDomain,
		PanelSubdomain: body.PanelSubdomain,
	})
	if err != nil {
		return authSetupError(err)
	}

	fc, ok := FiberFromContext(ctx)
	if ok {
		applySessionCookies(fc, result.Tokens, h.cfg.CookieSecure)
	}

	user := mapUser(result.User)
	return genapi.PostAuthSetup201JSONResponse{
		User:       &user,
		MainDomain: &result.MainDomain,
		PanelUrl:   &result.PanelURL,
	}, nil
}

func authSetupError(err error) (genapi.PostAuthSetupResponseObject, error) {
	var ve *auth.ValidationError
	switch {
	case errors.Is(err, auth.ErrAlreadyInitialized):
		return genapi.PostAuthSetup409ApplicationProblemPlusJSONResponse{
			AlreadyInitializedApplicationProblemPlusJSONResponse: genapi.AlreadyInitializedApplicationProblemPlusJSONResponse(problemAlreadyInitialized()),
		}, nil
	case errors.As(err, &ve):
		errs := make([]genapi.FieldError, 0, len(ve.Fields))
		for k, v := range ve.Fields {
			errs = append(errs, genapi.FieldError{Field: k, Message: v})
		}
		return genapi.PostAuthSetup422ApplicationProblemPlusJSONResponse{
			ValidationErrorApplicationProblemPlusJSONResponse: genapi.ValidationErrorApplicationProblemPlusJSONResponse(validationProblems(ve.Detail, errs)),
		}, nil
	default:
		return nil, err
	}
}

func (h *Handler) PostAuthLogin(ctx context.Context, req genapi.PostAuthLoginRequestObject) (genapi.PostAuthLoginResponseObject, error) {
	if req.Body == nil {
		return genapi.PostAuthLogin401ApplicationProblemPlusJSONResponse{
			UnauthorizedApplicationProblemPlusJSONResponse: genapi.UnauthorizedApplicationProblemPlusJSONResponse(problemUnauthorized("invalid credentials")),
		}, nil
	}
	user, pair, err := h.auth.Login(ctx, string(req.Body.Email), req.Body.Password)
	if err != nil {
		if errors.Is(err, auth.ErrInvalidCredentials) {
			return genapi.PostAuthLogin401ApplicationProblemPlusJSONResponse{
				UnauthorizedApplicationProblemPlusJSONResponse: genapi.UnauthorizedApplicationProblemPlusJSONResponse(problemUnauthorized("invalid email or password")),
			}, nil
		}
		return nil, err
	}
	if fc, ok := FiberFromContext(ctx); ok {
		applySessionCookies(fc, pair, h.cfg.CookieSecure)
	}
	return genapi.PostAuthLogin200JSONResponse(mapUser(user)), nil
}

func (h *Handler) PostAuthLogout(ctx context.Context, _ genapi.PostAuthLogoutRequestObject) (genapi.PostAuthLogoutResponseObject, error) {
	fc, ok := FiberFromContext(ctx)
	if ok {
		refresh := fc.Cookies(auth.RefreshCookieName)
		_ = h.auth.Logout(ctx, refresh)
		clearSessionCookies(fc, h.cfg.CookieSecure)
	}
	return genapi.PostAuthLogout204Response{}, nil
}

func (h *Handler) PostAuthRefresh(ctx context.Context, _ genapi.PostAuthRefreshRequestObject) (genapi.PostAuthRefreshResponseObject, error) {
	fc, ok := FiberFromContext(ctx)
	if !ok {
		return refresh401(), nil
	}
	pair, err := h.auth.Refresh(ctx, fc.Cookies(auth.RefreshCookieName))
	if err != nil {
		return refresh401(), nil
	}
	applySessionCookies(fc, pair, h.cfg.CookieSecure)
	return genapi.PostAuthRefresh200Response{}, nil
}

func refresh401() genapi.PostAuthRefresh401ApplicationProblemPlusJSONResponse {
	return genapi.PostAuthRefresh401ApplicationProblemPlusJSONResponse{
		UnauthorizedApplicationProblemPlusJSONResponse: genapi.UnauthorizedApplicationProblemPlusJSONResponse(problemUnauthorized("invalid or expired refresh token")),
	}
}

func (h *Handler) GetAuthMe(ctx context.Context, _ genapi.GetAuthMeRequestObject) (genapi.GetAuthMeResponseObject, error) {
	userID, ok := UserIDFromContext(ctx)
	if !ok {
		return genapi.GetAuthMe401ApplicationProblemPlusJSONResponse{
			UnauthorizedApplicationProblemPlusJSONResponse: genapi.UnauthorizedApplicationProblemPlusJSONResponse(problemUnauthorized("missing authentication")),
		}, nil
	}
	user, err := h.auth.UserByID(ctx, userID)
	if err != nil {
		return nil, err
	}
	return genapi.GetAuthMe200JSONResponse(mapUser(user)), nil
}

func (h *Handler) PatchAuthMe(ctx context.Context, req genapi.PatchAuthMeRequestObject) (genapi.PatchAuthMeResponseObject, error) {
	userID, ok := UserIDFromContext(ctx)
	if !ok {
		return genapi.PatchAuthMe401ApplicationProblemPlusJSONResponse{
			UnauthorizedApplicationProblemPlusJSONResponse: genapi.UnauthorizedApplicationProblemPlusJSONResponse(problemUnauthorized("missing authentication")),
		}, nil
	}
	var upd auth.ProfileUpdate
	if req.Body != nil {
		upd.Name = req.Body.Name
		upd.CurrentPassword = req.Body.CurrentPassword
		upd.NewPassword = req.Body.NewPassword
	}
	user, err := h.auth.UpdateProfile(ctx, userID, upd)
	if err != nil {
		var ve *auth.ValidationError
		if errors.As(err, &ve) {
			errs := make([]genapi.FieldError, 0, len(ve.Fields))
			for k, v := range ve.Fields {
				errs = append(errs, genapi.FieldError{Field: k, Message: v})
			}
			return genapi.PatchAuthMe422ApplicationProblemPlusJSONResponse{
				ValidationErrorApplicationProblemPlusJSONResponse: genapi.ValidationErrorApplicationProblemPlusJSONResponse(validationProblems(ve.Detail, errs)),
			}, nil
		}
		return nil, err
	}
	return genapi.PatchAuthMe200JSONResponse(mapUser(user)), nil
}

func (h *Handler) GetSettings(ctx context.Context, _ genapi.GetSettingsRequestObject) (genapi.GetSettingsResponseObject, error) {
	if _, ok := UserIDFromContext(ctx); !ok {
		return genapi.GetSettings401ApplicationProblemPlusJSONResponse{
			UnauthorizedApplicationProblemPlusJSONResponse: genapi.UnauthorizedApplicationProblemPlusJSONResponse(problemUnauthorized("missing authentication")),
		}, nil
	}
	s, err := h.settings.Get(ctx)
	if err != nil {
		return nil, err
	}
	return genapi.GetSettings200JSONResponse(s), nil
}

func (h *Handler) PatchSettings(ctx context.Context, req genapi.PatchSettingsRequestObject) (genapi.PatchSettingsResponseObject, error) {
	if _, ok := UserIDFromContext(ctx); !ok {
		return genapi.PatchSettings401ApplicationProblemPlusJSONResponse{
			UnauthorizedApplicationProblemPlusJSONResponse: genapi.UnauthorizedApplicationProblemPlusJSONResponse(problemUnauthorized("missing authentication")),
		}, nil
	}
	var patch genapi.SettingsPatch
	if req.Body != nil {
		patch = *req.Body
	}
	s, err := h.settings.Patch(ctx, patch)
	if err != nil {
		return nil, err
	}
	return genapi.PatchSettings200JSONResponse(s), nil
}
