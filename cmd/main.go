package main

import (
	"database/sql"
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"

	"board/internal/adapters/minio"
	"board/internal/adapters/repositories"
	"board/internal/adapters/repositories/redis"
	"board/internal/common"
	"board/internal/core/ports"
	"board/internal/core/services"
	"board/internal/handlers/posthandler"
	"board/internal/handlers/sessionhandler"

	_ "github.com/jackc/pgx/v5/stdlib"
)

func UsageText() {
	fmt.Println(`hacker board

Usage:
  1337b04rd [--port <N>]  
  1337b04rd --help

Options:
  --help       Show this screen.
  --port N     Port number.`)
}

func main() {
	port := flag.String("port", "8080", "Port number to run server")
	flag.Usage = UsageText

	flag.Parse()

	dbUser := os.Getenv("DB_USER")
	dbHost := os.Getenv("DB_HOST")
	dbPort := os.Getenv("DB_PORT")
	dbPass := os.Getenv("DB_PASS")
	dbName := os.Getenv("DB_NAME")

	if err := common.LoadConfig(); err != nil {
		log.Fatal(err)
	}
	mc := minio.NewMinio()

	RdsAddr := os.Getenv("REDIS_ADDR")
	dsn := fmt.Sprintf("user=%s password=%s host=%s port=%s database=%s sslmode=disable", dbUser, dbPass, dbHost, dbPort, dbName)
	db, err := sql.Open("pgx", dsn)
	if err != nil {
		fmt.Printf("Unable to create connection %v", err)
		os.Exit(1)
	}
	defer db.Close()
	rds := redis.RedisInit(RdsAddr)
	var sessionCache ports.Session = rds
	var database ports.PostRepo = repositories.NewDb(db)
	var service ports.PostService = services.NewService(mc, sessionCache, database)
	service.CleanUpTicker()

	handler := posthandler.NewHandler(service)
	sessionHandler := sessionhandler.NewSession(service)

	mux := http.NewServeMux()

	mux.Handle("/catalog", sessionHandler.SetCookie(http.HandlerFunc(handler.GetPostHandler)))

	mux.Handle("GET /create-post", sessionHandler.SetCookie(http.HandlerFunc(handler.CreatePost)))
	mux.Handle("GET /post/{PostID}", sessionHandler.SetCookie(http.HandlerFunc(handler.PostHandler)))

	mux.HandleFunc("POST /submit-post", handler.SubmitPost)
	mux.Handle("POST /submit-comment", sessionHandler.SetCookie(http.HandlerFunc(handler.SubmitComment)))

	mux.Handle("GET /archive", sessionHandler.SetCookie(http.HandlerFunc(handler.ArchivePost)))
	mux.Handle("GET /archive-post/{PostID}", sessionHandler.SetCookie(http.HandlerFunc(handler.Archive)))

	fmt.Printf("listetning on port%s\n", *port)

	log.Fatal(http.ListenAndServe(":"+*port, mux))
}
