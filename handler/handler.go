package handler

import (
	"raven-backend/services/db"
	"raven-backend/services/rss"
)

type Handler struct {
	DB  *db.DB
	Rss *rss.RssHandler
}

func NewHandler(db *db.DB, rssHandler *rss.RssHandler) *Handler {
	return &Handler{DB: db, Rss: rssHandler}
}
