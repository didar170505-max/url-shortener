package repository

import (
	"errors"

	"url-shortener/models"

	"gorm.io/gorm"
)

type FavoriteURLRepository interface {
	Exists(userID uint, urlID uint) (bool, error)
	Add(userID uint, urlID uint) error
	Remove(userID uint, urlID uint) error
	ListFavoriteURLs(userID uint, page int, limit int) (urls []models.URL, total int64, err error)
}

type GormFavoriteURLRepository struct {
	db *gorm.DB
}

func NewGormFavoriteURLRepository(db *gorm.DB) *GormFavoriteURLRepository {
	return &GormFavoriteURLRepository{db: db}
}

func (r *GormFavoriteURLRepository) Exists(userID uint, urlID uint) (bool, error) {
	var count int64
	if err := r.db.Model(&models.FavoriteURL{}).
		Where("user_id = ? AND url_id = ?", userID, urlID).
		Count(&count).Error; err != nil {
		return false, err
	}
	return count > 0, nil
}

func (r *GormFavoriteURLRepository) Add(userID uint, urlID uint) error {
	f := &models.FavoriteURL{UserID: userID, URLID: urlID}
	return r.db.Create(f).Error
}

func (r *GormFavoriteURLRepository) Remove(userID uint, urlID uint) error {
	res := r.db.Where("user_id = ? AND url_id = ?", userID, urlID).Delete(&models.FavoriteURL{})
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return ErrNotFound
	}
	return nil
}

func (r *GormFavoriteURLRepository) ListFavoriteURLs(userID uint, page int, limit int) ([]models.URL, int64, error) {
	if page < 1 {
		page = 1
	}
	if limit < 1 {
		limit = 10
	}
	offset := (page - 1) * limit

	var total int64
	if err := r.db.Model(&models.FavoriteURL{}).Where("user_id = ?", userID).Count(&total).Error; err != nil {
		return nil, 0, err
	}

	var urls []models.URL
	err := r.db.Model(&models.URL{}).
		Joins("JOIN favorite_urls f ON f.url_id = urls.id").
		Where("f.user_id = ?", userID).
		Order("f.created_at DESC").
		Offset(offset).
		Limit(limit).
		Find(&urls).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return []models.URL{}, total, nil
		}
		return nil, 0, err
	}

	return urls, total, nil
}

