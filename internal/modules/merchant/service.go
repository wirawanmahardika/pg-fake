package merchant

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"strings"

	"github.com/google/uuid"
)

type Service struct {
	repo *Repository
}

func NewService(repo *Repository) *Service {
	return &Service{repo: repo}
}

func (s *Service) List(ctx context.Context) ([]Merchant, error) {
	return s.repo.FindAll(ctx)
}

func (s *Service) GetByID(ctx context.Context, id string) (*Merchant, error) {
	return s.repo.FindByID(ctx, id)
}

func (s *Service) Count(ctx context.Context) (int64, error) {
	return s.repo.Count(ctx)
}

// AuthenticateServerKey satisfies middleware.ServerKeyValidator.
func (s *Service) AuthenticateServerKey(ctx context.Context, serverKey string) (any, error) {
	m, err := s.repo.FindByServerKey(ctx, serverKey)
	if err != nil {
		return nil, err
	}
	if !m.IsActive {
		return nil, ErrMerchantInactive
	}
	return m, nil
}

func (s *Service) Create(ctx context.Context, input CreateInput) (*Merchant, error) {
	name := strings.TrimSpace(input.Name)
	if name == "" {
		return nil, ErrInvalidMerchantInput
	}

	expiry := input.DefaultExpiryMins
	if expiry <= 0 {
		expiry = 1440
	}

	m := &Merchant{
		ID:                uuid.NewString(),
		Name:              name,
		MerchantCode:      "G" + randomHex(5),
		ServerKey:         "PGF-server-" + randomHex(12),
		ClientKey:         "PGF-client-" + randomHex(12),
		NotificationURL:   strings.TrimSpace(input.NotificationURL),
		FinishURL:         strings.TrimSpace(input.FinishURL),
		UnfinishURL:       strings.TrimSpace(input.UnfinishURL),
		ErrorURL:          strings.TrimSpace(input.ErrorURL),
		DefaultExpiryMins: expiry,
		IsActive:          true,
	}

	if err := s.repo.Create(ctx, m); err != nil {
		return nil, err
	}
	return m, nil
}

func (s *Service) Update(ctx context.Context, id string, input UpdateInput) (*Merchant, error) {
	m, err := s.repo.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}

	name := strings.TrimSpace(input.Name)
	if name == "" {
		return nil, ErrInvalidMerchantInput
	}

	m.Name = name
	m.NotificationURL = strings.TrimSpace(input.NotificationURL)
	m.FinishURL = strings.TrimSpace(input.FinishURL)
	m.UnfinishURL = strings.TrimSpace(input.UnfinishURL)
	m.ErrorURL = strings.TrimSpace(input.ErrorURL)
	if input.DefaultExpiryMins > 0 {
		m.DefaultExpiryMins = input.DefaultExpiryMins
	}

	if err := s.repo.Update(ctx, m); err != nil {
		return nil, err
	}
	return m, nil
}

func (s *Service) ToggleActive(ctx context.Context, id string) (*Merchant, error) {
	m, err := s.repo.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}
	m.IsActive = !m.IsActive
	if err := s.repo.Update(ctx, m); err != nil {
		return nil, err
	}
	return m, nil
}

func (s *Service) RegenerateKeys(ctx context.Context, id string) (*Merchant, error) {
	m, err := s.repo.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}
	m.ServerKey = "PGF-server-" + randomHex(12)
	m.ClientKey = "PGF-client-" + randomHex(12)
	if err := s.repo.Update(ctx, m); err != nil {
		return nil, err
	}
	return m, nil
}

func randomHex(nBytes int) string {
	b := make([]byte, nBytes)
	if _, err := rand.Read(b); err != nil {
		return fmt.Sprintf("%d", uuid.New().ID())
	}
	return strings.ToUpper(hex.EncodeToString(b))
}
