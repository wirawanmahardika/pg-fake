package auth

import (
	"crypto/subtle"
	"errors"
	"time"

	"github.com/wirawan/pg-fake/internal/platform/config"
	"github.com/wirawan/pg-fake/internal/platform/middleware"
)

var ErrInvalidCredentials = errors.New("username atau password salah")

type Service struct {
	cfg config.Config
}

func NewService(cfg config.Config) *Service {
	return &Service{cfg: cfg}
}

func (s *Service) Login(username, password string) (string, error) {
	userMatch := subtle.ConstantTimeCompare([]byte(username), []byte(s.cfg.AdminUser)) == 1
	passMatch := subtle.ConstantTimeCompare([]byte(password), []byte(s.cfg.AdminPassword)) == 1
	if !userMatch || !passMatch {
		return "", ErrInvalidCredentials
	}
	return middleware.CreateSessionToken(username, s.cfg.SessionSecret, 24*time.Hour), nil
}
