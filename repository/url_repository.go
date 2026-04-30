package repository

import (
	"errors"

	"url-shortener/models"

	"gorm.io/gorm"
)

type URLRepository interface {
	Create(url *models.URL) error
	FindByShortCode(shortCode string) (*models.URL, error)
	FindByID(id uint) (*models.URL, error)
	ListByUserID(userID uint) ([]models.URL, error)
	FindByIDForUser(id uint, userID uint) (*models.URL, error)
	UpdateOriginalURL(id uint, userID uint, originalURL string) (*models.URL, error)
	DeleteForUser(id uint, userID uint) error
	IncrementClickCountByShortCode(shortCode string) error
}

type GormURLRepository struct {
	db *gorm.DB
}

func NewGormURLRepository(db *gorm.DB) *GormURLRepository {
	return &GormURLRepository{db: db}
}

func (r *GormURLRepository) Create(url *models.URL) error {
	return r.db.Create(url).Error
}

func (r *GormURLRepository) FindByShortCode(shortCode string) (*models.URL, error) {
	var u models.URL
	if err := r.db.Where("short_code = ?", shortCode).First(&u).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return &u, nil
}

func (r *GormURLRepository) FindByID(id uint) (*models.URL, error) {
	var u models.URL
	if err := r.db.First(&u, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return &u, nil
}

func (r *GormURLRepository) ListByUserID(userID uint) ([]models.URL, error) {
	var urls []models.URL
	if err := r.db.Where("user_id = ?", userID).Order("id desc").Find(&urls).Error; err != nil {
		return nil, err
	}
	return urls, nil
}

func (r *GormURLRepository) FindByIDForUser(id uint, userID uint) (*models.URL, error) {
	var u models.URL
	if err := r.db.Where("id = ? AND user_id = ?", id, userID).First(&u).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return &u, nil
}

func (r *GormURLRepository) UpdateOriginalURL(id uint, userID uint, originalURL string) (*models.URL, error) {
	var u models.URL
	if err := r.db.Where("id = ? AND user_id = ?", id, userID).First(&u).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	u.OriginalURL = originalURL
	if err := r.db.Save(&u).Error; err != nil {
		return nil, err
	}
	return &u, nil
}

func (r *GormURLRepository) DeleteForUser(id uint, userID uint) error {
	res := r.db.Where("id = ? AND user_id = ?", id, userID).Delete(&models.URL{})
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return ErrNotFound
	}
	return nil
}

func (r *GormURLRepository) IncrementClickCountByShortCode(shortCode string) error {
	res := r.db.Model(&models.URL{}).Where("short_code = ?", shortCode).UpdateColumn("click_count", gorm.Expr("click_count + 1"))
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return ErrNotFound
	}
	return nil
}

