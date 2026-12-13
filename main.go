package main

import (
	"log"
	"os"

	_ "inventory_management/docs"
	"inventory_management/internal/database"
	"inventory_management/internal/middleware"
	"inventory_management/internal/router"

	"github.com/joho/godotenv"
)

// @title           Inventory Management API
// @version         1.0
// @description     RESTful API for managing inventory items with UUID primary keys, PostgreSQL/GORM persistence, pagination, sorting, filtering, and token-bucket rate limiting.
// @host            localhost:8080
// @BasePath        /

func main() {
	if err := godotenv.Load(); err != nil && !os.IsNotExist(err) {
		log.Printf("Warning: failed to load .env file: %v", err)
	}

	dsn := database.BuildDSN()

	db, err := database.InitDatabase(dsn)
	if err != nil {
		log.Fatalf("Database initialization failed: %v", err)
	}
	log.Println("Server successfully connected to the database and seeded data.")

	// Rate limiter: 1 request per second per client IP, burst capacity of 5 requests.
	rateLimiter := middleware.NewRateLimiter(1, 5)
	defer rateLimiter.Stop()

	r := router.SetupRouter(db, rateLimiter)

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	log.Printf("Starting Inventory Management API server on http://localhost:%s", port)
	log.Printf("Swagger UI available at http://localhost:%s/swagger/index.html", port)
	if err := r.Run(":" + port); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}
