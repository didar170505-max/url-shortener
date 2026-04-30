package service

import (
	"errors"

	"url-shortener/models"
	"url-shortener/repository"
)

var (
	ErrAlreadyExists = errors.New("already exists")
)

type FavoriteURLService struct {
	favorites repository.FavoriteURLRepository
	urls      repository.URLRepository
}

func NewFavoriteURLService(favorites repository.FavoriteURLRepository, urls repository.URLRepository) *FavoriteURLService {
	return &FavoriteURLService{
		favorites: favorites,
		urls:      urls,
	}
}

func (s *FavoriteURLService) List(userID uint, page, limit int) ([]models.URL, int64, error) {
	return s.favorites.ListFavoriteURLs(userID, page, limit)
}

func (s *FavoriteURLService) Add(userID uint, urlID uint) error {
	// Ensure URL exists.
	if _, err := s.urls.FindByID(urlID); err != nil {
		return err
	}

	exists, err := s.favorites.Exists(userID, urlID)
	if err != nil {
		return err
	}
	if exists {
		return ErrAlreadyExists
	}

	return s.favorites.Add(userID, urlID)
}

func (s *FavoriteURLService) Remove(userID uint, urlID uint) error {
	// Ensure URL exists to give clear message when book/url id is invalid.
	if _, err := s.urls.FindByID(urlID); err != nil {
		return err
	}

	return s.favorites.Remove(userID, urlID)
}

