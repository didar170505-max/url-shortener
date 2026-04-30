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

type FavoriteURLHandler struct {
	favs *service.FavoriteURLService
}

func NewFavoriteURLHandler(favs *service.FavoriteURLService) *FavoriteURLHandler {
	return &FavoriteURLHandler{favs: favs}
}

func (h *FavoriteURLHandler) List(c *gin.Context) {
	userID := middleware.MustGetUserID(c)

	page := parseQueryInt(c, "page", 1)
	limit := parseQueryInt(c, "limit", 10)
	if page < 1 || limit < 1 || limit > 100 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid pagination params"})
		return
	}

	urls, total, err := h.favs.List(userID, page, limit)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "internal server error"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"data":  urls,
		"page":  page,
		"limit": limit,
		"total": total,
	})
}

func (h *FavoriteURLHandler) Add(c *gin.Context) {
	userID := middleware.MustGetUserID(c)
	urlID, err := parseUintParam(c.Param("id"))
	if err != nil || urlID == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid url id"})
		return
	}

	err = h.favs.Add(userID, urlID)
	if err != nil {
		switch {
		case errors.Is(err, service.ErrAlreadyExists):
			c.JSON(http.StatusOK, gin.H{"message": "already in favorites"})
			return
		case errors.Is(err, repository.ErrNotFound):
			c.JSON(http.StatusNotFound, gin.H{"error": "url not found"})
			return
		default:
			c.JSON(http.StatusInternalServerError, gin.H{"error": "internal server error"})
			return
		}
	}

	c.JSON(http.StatusCreated, gin.H{"message": "added to favorites"})
}

func (h *FavoriteURLHandler) Remove(c *gin.Context) {
	userID := middleware.MustGetUserID(c)
	urlID, err := parseUintParam(c.Param("id"))
	if err != nil || urlID == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid url id"})
		return
	}

	err = h.favs.Remove(userID, urlID)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": "favorite not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "internal server error"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "removed from favorites"})
}

func parseQueryInt(c *gin.Context, key string, def int) int {
	v := c.Query(key)
	if v == "" {
		return def
	}
	i, err := strconv.Atoi(v)
	if err != nil {
		return def
	}
	return i
}

