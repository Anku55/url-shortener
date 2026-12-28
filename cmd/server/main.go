package main

import (
	"context"
	"log"
	"net/http"
	"time"

	"github.com/Anku55/url-shortener/internal/config"
	"github.com/Anku55/url-shortener/internal/handler"
	"github.com/Anku55/url-shortener/internal/service"
	"github.com/Anku55/url-shortener/internal/storage"
)

func main() {
	// 1. Load database configuration
	dbCfg, err := config.LoadDatabaseConfig()
	if err != nil {
		log.Fatalf("failed to load database config: %v", err)
	}

	// 2. Create a context for database initialization
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	// 3. Initialize PostgreSQL connection pool
	pool, err := storage.NewPostgresPool(ctx, dbCfg.URL)
	if err != nil {
		log.Fatalf("failed to initialize postgres pool: %v", err)
	}
	defer pool.Close()

	// 4. Initialize PostgreSQL storage
	store := storage.NewPostgresStorage(pool)

	// 5. Initialize service and handler
	urlService := service.NewURLService(store, service.GenerateShortCode)
	urlHandler := handler.NewURLHandler(urlService)

	// 6. Register HTTP routes
	http.HandleFunc("/shorten", urlHandler.Shorten)
	http.HandleFunc("/", urlHandler.Redirect)

	// 7. Start HTTP server
	log.Println("Server running on http://localhost:8080")

	if err := http.ListenAndServe(":8080", nil); err != nil {
		log.Fatalf("HTTP server error: %v", err)
	}
}
