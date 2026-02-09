package main

import (
	"log"
	"net/http"
	"retail-pulse-kc/api-server/db"
	"retail-pulse-kc/api-server/routes"
)

func main() {
	// Initialize database
	if err := db.InitDB(); err != nil {
		log.Fatalf("Failed to initialize database: %v", err)
	}

	// Migrate models
	if err := db.MigrateDB(); err != nil {
		log.Fatalf("Failed to migrate database: %v", err)
	}

	// Load store master
	if err := db.LoadStoreMaster("store_master.csv"); err != nil {
		log.Fatalf("Failed to load store master: %v", err)
	}

	// Start API server
	router := routes.SetupRoutes()
	log.Println("API Server is running on :8080")
	log.Fatal(http.ListenAndServe(":8080", router))
}
