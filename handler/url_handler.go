package handler

import (
	"errors"
	"net/http"
	"strconv"

	"url-shortener/middleware"
	"url-shortener/repository"
	"url-shortener/service"

	"github.com/gin-gonic/gin"
)

type URLHandler struct {
	urls *service.URLService
}

func NewURLHandler(urls *service.URLService) *URLHandler {
	return &URLHandler{urls: urls}
}

type shortenRequest struct {
	OriginalURL string `json:"original_url" binding:"required"`
}

func (h *URLHandler) Shorten(c *gin.Context) {
	var req shortenRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request body"})
		return
	}

	userID := middleware.MustGetUserID(c)
	u, shortURL, err := h.urls.Shorten(userID, req.OriginalURL)
	if err != nil {
		if errors.Is(err, service.ErrValidation) {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid url"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "internal server error"})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"id":           u.ID,
		"original_url": u.OriginalURL,
		"short_code":   u.ShortCode,
		"short_url":    shortURL,
		"click_count":  u.ClickCount,
		"created_at":   u.CreatedAt,
	})
}

func (h *URLHandler) Redirect(c *gin.Context) {
	code := c.Param("shortCode")
	u, err := h.urls.Resolve(code)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": "short url not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "internal server error"})
		return
	}

	// Best-effort increment (do not block redirect on increment failure).
	_ = h.urls.IncrementClick(code)
	c.Redirect(http.StatusFound, u.OriginalURL)
}

func (h *URLHandler) ListUserURLs(c *gin.Context) {
	userID := middleware.MustGetUserID(c)
	urls, err := h.urls.ListUserURLs(userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "internal server error"})
		return
	}
	c.JSON(http.StatusOK, urls)
}

func (h *URLHandler) GetUserURL(c *gin.Context) {
	userID := middleware.MustGetUserID(c)
	id, err := parseUintParam(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}

	u, err := h.urls.GetUserURL(userID, id)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": "url not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "internal server error"})
		return
	}
	c.JSON(http.StatusOK, u)
}

type updateURLRequest struct {
	OriginalURL string `json:"original_url" binding:"required"`
}

func (h *URLHandler) UpdateUserURL(c *gin.Context) {
	userID := middleware.MustGetUserID(c)
	id, err := parseUintParam(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}

	var req updateURLRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request body"})
		return
	}

	u, err := h.urls.UpdateUserURL(userID, id, req.OriginalURL)
	if err != nil {
		if errors.Is(err, service.ErrValidation) {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid url"})
			return
		}
		if errors.Is(err, repository.ErrNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": "url not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "internal server error"})
		return
	}
	c.JSON(http.StatusOK, u)
}

func (h *URLHandler) DeleteUserURL(c *gin.Context) {
	userID := middleware.MustGetUserID(c)
	id, err := parseUintParam(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}

	if err := h.urls.DeleteUserURL(userID, id); err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": "url not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "internal server error"})
		return
	}
	c.Status(http.StatusNoContent)
}

func (h *URLHandler) Stats(c *gin.Context) {
	code := c.Param("shortCode")
	u, err := h.urls.Resolve(code)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": "short url not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "internal server error"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"short_code":   u.ShortCode,
		"original_url": u.OriginalURL,
		"click_count":  u.ClickCount,
		"created_at":   u.CreatedAt,
		"user_id":      u.UserID,
	})
}

func parseUintParam(v string) (uint, error) {
	i, err := strconv.ParseUint(v, 10, 64)
	if err != nil {
		return 0, err
	}
	return uint(i), nil
}

