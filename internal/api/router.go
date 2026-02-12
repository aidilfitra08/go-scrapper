package api

import (
	"go-scrapper/internal/config"
	"go-scrapper/internal/storage"

	"github.com/gin-gonic/gin"
)

func NewRouter(store *storage.ItemStore, cfg config.Config) *gin.Engine {
	router := gin.New()
	router.Use(gin.Recovery())

	handler := Handler{
		Store:    store,
		MaxItems: cfg.MaxItems,
	}

	router.GET("/healthz", handler.Healthz)
	router.GET("/v1/items", handler.ListItems)

	return router
}
