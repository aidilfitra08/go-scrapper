package api

import (
	"net/http"
	"strconv"

	"go-scrapper/internal/storage"

	"github.com/gin-gonic/gin"
)

type Handler struct {
	Store    *storage.ItemStore
	MaxItems int
}

func (h *Handler) Healthz(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"status": "ok"})
}

func (h *Handler) ListItems(c *gin.Context) {
	source := c.Query("source")
	limit := parseInt(c.Query("limit"), h.MaxItems)
	offset := parseInt(c.Query("offset"), 0)

	if limit > h.MaxItems {
		limit = h.MaxItems
	}
	if limit <= 0 {
		limit = h.MaxItems
	}
	if offset < 0 {
		offset = 0
	}

	items, err := h.Store.ListItems(c.Request.Context(), source, limit, offset)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to list items"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": items})
}

func parseInt(value string, fallback int) int {
	if value == "" {
		return fallback
	}
	parsed, err := strconv.Atoi(value)
	if err != nil {
		return fallback
	}
	return parsed
}
