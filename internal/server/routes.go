package server

import (
	"database/sql"
	"errors"
	"fmt"
	"log"
	"net/http"
	"time"
	"url-shortener/internal/database"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/jaevor/go-nanoid"
)

func (s *Server) RegisterRoutes() http.Handler {
	r := gin.Default()
	r.Use(cors.New(cors.Config{
		AllowMethods:     []string{"GET", "POST", "PUT", "DELETE", "OPTIONS", "PATCH"},
		AllowHeaders:     []string{"Accept", "Authorization", "Content-Type"},
		AllowCredentials: true,
		AllowAllOrigins:  true,
	}))
	r.POST("/", s.UrlShortenerHandler)
	r.GET(":id", s.RedirectHandler)
	return r
}

type UrlShortenerBody struct {
	Url string `json:"url" binding:"required"`
}
type Response struct {
	Url string `json:"url"`
}

func (s *Server) UrlShortenerHandler(c *gin.Context) {
	var body UrlShortenerBody
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	nanoid, err := nanoid.Custom("abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ", 8)
	if err != nil {
		log.Printf("Error generatingIds: %v", err.Error())
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Internal server Error"})
		return
	}
	shortUrl, err := s.db.CreateUrl(c.Request.Context(), database.CreateUrlParams{
		ID:          uuid.New(),
		Url:         nanoid(),
		OriginalUrl: body.Url,
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	})
	if err != nil {
		log.Printf("Error Creating shorturl %v", err.Error())
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Internal Server Error"})
		return
	}
	c.JSON(http.StatusCreated, Response{Url: fmt.Sprintf("%s/%s", s.BaseUrl, shortUrl.Url)})
}

type Params struct {
	ID string `uri:"id" binding:"required"`
}

func (s *Server) RedirectHandler(c *gin.Context) {
	var params Params
	if err := c.ShouldBindUri(&params); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	url, error := s.db.GetUrlByShortUrl(c.Request.Context(), params.ID)
	if error != nil {
		if errors.Is(error, sql.ErrNoRows) {
			c.JSON(http.StatusNotFound, gin.H{"error": "Url Doens't exits"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Internal Server Error"})
		return
	}
	c.Redirect(http.StatusMovedPermanently, url.OriginalUrl)
}
