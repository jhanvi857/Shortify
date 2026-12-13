package service

import (
	"errors"
	"math/rand"
	"net/url"
	"regexp"
	"strings"
	"time"

	"github.com/jhanvi857/Shortify/backend/internal/model"
	"github.com/jhanvi857/Shortify/backend/internal/repository"
)

var (
	ErrInvalidURL    = errors.New("invalid url")
	ErrInvalidAlias  = errors.New("invalid custom alias")
	ErrInvalidExpiry = errors.New("invalid expiry option")
	ErrAliasTaken    = errors.New("custom alias already in use")
	ErrExpired       = errors.New("url has expired")
)

const charset = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"

var aliasPattern = regexp.MustCompile(`^[a-zA-Z0-9-_]+$`)

var reservedAliases = map[string]bool{
	"api":        true,
	"styles.css": true,
	"app.js":     true,
}

type URLService struct {
	repo *repository.URLRepo
}

func NewURLService(repo *repository.URLRepo) *URLService {
	return &URLService{repo: repo}
}

func (s *URLService) Shorten(raw, customAlias, expiry string, userID int) (*model.URL, error) {
	raw = strings.TrimSpace(raw)
	parsed, err := url.ParseRequestURI(raw)
	if err != nil || parsed.Host == "" || (parsed.Scheme != "http" && parsed.Scheme != "https") {
		return nil, ErrInvalidURL
	}

	expiresAt, err := parseExpiry(expiry)
	if err != nil {
		return nil, err
	}

	alias := strings.TrimSpace(customAlias)
	if alias != "" {
		if !aliasPattern.MatchString(alias) || reservedAliases[strings.ToLower(alias)] {
			return nil, ErrInvalidAlias
		}
		u := &model.URL{
			ShortCode: alias,
			LongURL:   raw,
			Custom:    alias,
			UserID:    &userID,
			ExpiresAt: expiresAt,
		}
		if err := s.repo.Save(u); err != nil {
			if errors.Is(err, repository.ErrAlreadyExists) {
				return nil, ErrAliasTaken
			}
			return nil, err
		}
		return u, nil
	}

	// retry in case the random code collides (short_code is UNIQUE in DB)
	for i := 0; i < 3; i++ {
		u := &model.URL{
			ShortCode: randomCode(6),
			LongURL:   raw,
			UserID:    &userID,
			ExpiresAt: expiresAt,
		}
		if err = s.repo.Save(u); err == nil {
			return u, nil
		}
		if !errors.Is(err, repository.ErrAlreadyExists) {
			return nil, err
		}
	}
	return nil, err
}

func (s *URLService) Resolve(code string) (*model.URL, error) {
	u, err := s.repo.FindByCode(code)
	if err != nil {
		return nil, err
	}
	if u.ExpiresAt != nil && time.Now().After(*u.ExpiresAt) {
		return nil, ErrExpired
	}
	return u, nil
}

func (s *URLService) ListByUser(userID int) ([]*model.URL, error) {
	return s.repo.ListByUser(userID)
}

func (s *URLService) DeleteForUser(code string, userID int) error {
	return s.repo.DeleteByCodeForUser(code, userID)
}

func (s *URLService) ClearAllForUser(userID int) error {
	return s.repo.DeleteAllForUser(userID)
}

func parseExpiry(expiry string) (*time.Time, error) {
	now := time.Now()
	switch strings.TrimSpace(strings.ToLower(expiry)) {
	case "", "never":
		return nil, nil
	case "24h":
		t := now.Add(24 * time.Hour)
		return &t, nil
	case "7d":
		t := now.Add(7 * 24 * time.Hour)
		return &t, nil
	case "30d":
		t := now.Add(30 * 24 * time.Hour)
		return &t, nil
	default:
		return nil, ErrInvalidExpiry
	}
}

func randomCode(n int) string {
	b := make([]byte, n)
	for i := range b {
		b[i] = charset[rand.Intn(len(charset))]
	}
	return string(b)
}
