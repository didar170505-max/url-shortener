package service

import (
	"errors"
	"fmt"

	"url-shortener/models"
	"url-shortener/repository"
	"url-shortener/utils"
)

type URLService struct {
	urls           repository.URLRepository
	shortCodeLen   int
	shortCodeTries int
	baseURL        string
}

func NewURLService(urls repository.URLRepository, baseURL string, shortCodeLen, shortCodeTries int) *URLService {
	return &URLService{
		urls:           urls,
		shortCodeLen:   shortCodeLen,
		shortCodeTries: shortCodeTries,
		baseURL:        baseURL,
	}
}

func (s *URLService) Shorten(userID uint, originalURL string) (*models.URL, string, error) {
	if !utils.IsValidURL(originalURL) {
		return nil, "", ErrValidation
	}

	var lastErr error
	for i := 0; i < s.shortCodeTries; i++ {
		code, err := utils.RandomString(s.shortCodeLen)
		if err != nil {
			return nil, "", err
		}

		// Check collision quickly.
		if _, err := s.urls.FindByShortCode(code); err == nil {
			lastErr = fmt.Errorf("short code collision")
			continue
		} else if err != nil && !errors.Is(err, repository.ErrNotFound) {
			return nil, "", err
		}

		u := &models.URL{
			OriginalURL: originalURL,
			ShortCode:   code,
			UserID:      userID,
		}
		if err := s.urls.Create(u); err != nil {
			lastErr = err
			continue
		}

		return u, fmt.Sprintf("%s/%s", s.baseURL, u.ShortCode), nil
	}

	if lastErr == nil {
		lastErr = errors.New("failed to generate short code")
	}
	return nil, "", lastErr
}

func (s *URLService) Resolve(shortCode string) (*models.URL, error) {
	return s.urls.FindByShortCode(shortCode)
}

func (s *URLService) IncrementClick(shortCode string) error {
	return s.urls.IncrementClickCountByShortCode(shortCode)
}

func (s *URLService) ListUserURLs(userID uint) ([]models.URL, error) {
	return s.urls.ListByUserID(userID)
}

func (s *URLService) GetUserURL(userID uint, id uint) (*models.URL, error) {
	return s.urls.FindByIDForUser(id, userID)
}

func (s *URLService) UpdateUserURL(userID uint, id uint, originalURL string) (*models.URL, error) {
	if !utils.IsValidURL(originalURL) {
		return nil, ErrValidation
	}
	return s.urls.UpdateOriginalURL(id, userID, originalURL)
}

func (s *URLService) DeleteUserURL(userID uint, id uint) error {
	return s.urls.DeleteForUser(id, userID)
}

