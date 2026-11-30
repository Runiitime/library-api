package main

import (
	"context"
	"library-api/config"
	"library-api/handlers"
	"library-api/logger"
	"library-api/storage"
	"log"
)

// @title           Library API
// @version         1.0
// @description     API Server for Library application
// @termsOfService  http://swagger.io/terms/

// @host      localhost:9091
// @BasePath  /
func main() {
	logger.LoadLogger()

	ctx := context.Context(context.Background())
	cfg := config.GetConfig()

	strPostgres := storage.NewPostgres(ctx)

	if err := strPostgres.CreateConnection(cfg); err != nil {
		log.Fatal(err)
	}

	bookQuery := storage.NewBookQuery("library", strPostgres)

	log.Println("connected to database")

	hdls := handlers.NewHTTPHandlers(bookQuery)
	server := handlers.NewServer(hdls)

	log.Println("listening on port 9091")
	if err := server.StartServer(":9091"); err != nil {
		if err := strPostgres.CloseConnection(); err != nil {
			log.Fatal("close postgres connection error:", err)
		}
		log.Fatalln("failed to start HTTP server:", err)
	}
}
