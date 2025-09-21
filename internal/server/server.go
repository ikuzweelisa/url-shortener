package server

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"strconv"
	"time"
	"url-shortener/internal/database"

	"github.com/jackc/pgx/v5"
	_ "github.com/joho/godotenv/autoload"
	"github.com/redis/go-redis/v9"
)

type Server struct {
	port    int
	BaseUrl string
	db      *database.Queries
	kv      *redis.Client
}

func NewServer() *http.Server {
	port, _ := strconv.Atoi(os.Getenv("PORT"))
	var (
		dbName        = os.Getenv("DB_DATABASE")
		user          = os.Getenv("DB_USERNAME")
		password      = os.Getenv("DB_PASSWORD")
		host          = os.Getenv("DB_HOST")
		dbPort        = os.Getenv("DB_PORT")
		baseUrl       = os.Getenv("BASE_URL")
		redisUrl      = os.Getenv("REDIS_URL")
		redisPassword = os.Getenv("REDIS_PASSWORD")
		redisDb, _    = strconv.Atoi(os.Getenv("REDIS_DB"))
	)
	dbUrl := fmt.Sprintf("postgres://%s:%s@%s:%s/%s?sslmode=disable", user, password, host, dbPort, dbName)
	conn, err := pgx.Connect(context.Background(), dbUrl)
	if err != nil {
		log.Fatal("Error connecting to database", err)
	}
	kv := redis.NewClient(&redis.Options{
		Addr:     redisUrl,
		Password: redisPassword,
		DB:       redisDb,
	})

	NewServer := &Server{
		port:    port,
		BaseUrl: baseUrl,
		db:      database.New(conn),
		kv:      kv,
	}
	server := &http.Server{
		Addr:         fmt.Sprintf(":%d", NewServer.port),
		Handler:      NewServer.RegisterRoutes(),
		IdleTimeout:  time.Minute,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 30 * time.Second,
	}

	return server
}
