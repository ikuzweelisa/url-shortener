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
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jaevor/go-nanoid"
	"github.com/redis/go-redis/v9"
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
	r.GET(":url", s.RedirectHandler)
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
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			exiting, _ := s.db.GetUrlByOriginalUrl(c.Request.Context(), body.Url)
			c.JSON(http.StatusOK, Response{Url: fmt.Sprintf("%s/%s", s.BaseUrl, exiting.Url)})
			return
		}
		log.Printf("Error Creating short url %v", err.Error())
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Internal Server Error"})
		return
	}
	c.JSON(http.StatusCreated, Response{Url: fmt.Sprintf("%s/%s", s.BaseUrl, shortUrl.Url)})
}

type Params struct {
	Url string `uri:"url" binding:"required"`
}

func (s *Server) RedirectHandler(c *gin.Context) {
	var params Params
	if err := c.ShouldBindUri(&params); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	var url string
	url, err := s.kv.Get(c.Request.Context(), params.Url).Result()
	if err != nil {
		if err != redis.Nil {
			log.Printf("Error reading key:%s falling back to database instead", params.Url)
		}
		data, err := s.db.GetUrlByShortUrl(c.Request.Context(), params.Url)
		url = data.OriginalUrl
		if err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				c.JSON(http.StatusNotFound, gin.H{"error": "Resource doesn't exist"})
				return
			}
			log.Printf("Error Getting url from db:%v", err)
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Internal Server Error"})
			return
		}
		setErr := s.kv.Set(c.Request.Context(), data.Url, data.OriginalUrl, 24*time.Hour).Err()
		if setErr != nil {
			log.Printf("Error Writing to cache:%v", err)
		}
	}
	c.Redirect(http.StatusMovedPermanently, url)
}
