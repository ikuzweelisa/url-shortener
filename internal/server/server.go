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
)

type Server struct {
	port    int
	BaseUrl string
	db      *database.Queries
}

func NewServer() *http.Server {
	port, _ := strconv.Atoi(os.Getenv("PORT"))
	var (
		dbName   = os.Getenv("DB_DATABASE")
		user     = os.Getenv("DB_USERNAME")
		password = os.Getenv("DB_PASSWORD")
		host     = os.Getenv("DB_HOST")
		dbPort   = os.Getenv("DB_PORT")
		baseUrl  = os.Getenv("BASE_URL")
	)
	dbUrl := fmt.Sprintf("postgres://%s:%s@%s:%s/%s?sslmode=disable", user, password, host, dbPort, dbName)
	conn, err := pgx.Connect(context.Background(), dbUrl)
	if err != nil {
		log.Fatal("Error connecting to database", err)
	}

	NewServer := &Server{
		port:    port,
		BaseUrl: baseUrl,
		db:      database.New(conn),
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
