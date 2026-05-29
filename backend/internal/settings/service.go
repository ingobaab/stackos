package settings

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	genapi "github.com/stackos/stackos/backend/gen/api"
	"github.com/stackos/stackos/backend/internal/store"
)

type Service struct {
	q *store.Queries
}

func NewService(db *sql.DB) *Service {
	return &Service{q: store.New(db)}
}

func (s *Service) Get(ctx context.Context) (genapi.Settings, error) {
	rows, err := s.q.ListSettings(ctx)
	if err != nil {
		return genapi.Settings{}, err
	}
	m := map[string]string{}
	for _, row := range rows {
		m[row.Key] = row.Value
	}
	return buildSettings(m), nil
}

func (s *Service) Patch(ctx context.Context, patch genapi.SettingsPatch) (genapi.Settings, error) {
	if patch.MainDomain != nil {
		if err := s.q.UpsertSetting(ctx, store.UpsertSettingParams{Key: "main_domain", Value: *patch.MainDomain}); err != nil {
			return genapi.Settings{}, err
		}
	}
	if patch.PanelSubdomain != nil {
		if err := s.q.UpsertSetting(ctx, store.UpsertSettingParams{Key: "panel_subdomain", Value: *patch.PanelSubdomain}); err != nil {
			return genapi.Settings{}, err
		}
	}
	if patch.CertResolver != nil {
		if err := s.q.UpsertSetting(ctx, store.UpsertSettingParams{Key: "cert_resolver", Value: *patch.CertResolver}); err != nil {
			return genapi.Settings{}, err
		}
	}
	return s.Get(ctx)
}

func buildSettings(m map[string]string) genapi.Settings {
	out := genapi.Settings{}
	if v, ok := m["main_domain"]; ok {
		out.MainDomain = &v
	}
	if v, ok := m["panel_subdomain"]; ok {
		out.PanelSubdomain = &v
	}
	if v, ok := m["traefik_network"]; ok {
		out.TraefikNetwork = &v
	}
	if v, ok := m["cert_resolver"]; ok {
		out.CertResolver = &v
	}
	if out.MainDomain != nil && out.PanelSubdomain != nil {
		url := fmt.Sprintf("https://%s.%s", *out.PanelSubdomain, *out.MainDomain)
		out.PanelUrl = &url
	}
	return out
}

func GetOptional(ctx context.Context, q *store.Queries, key string) (string, error) {
	row, err := q.GetSetting(ctx, key)
	if errors.Is(err, sql.ErrNoRows) {
		return "", nil
	}
	if err != nil {
		return "", err
	}
	return row.Value, nil
}
