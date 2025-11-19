package main

import (
	"log"
	"net/http"
	"os"

	"nasvp/backend/internal/database"
	"nasvp/backend/internal/handlers"
	"nasvp/backend/internal/middleware"

	"github.com/gorilla/mux"
	"github.com/joho/godotenv"
)

func main() {
	// Load environment variables
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found, using environment variables")
	}

	// Initialize database connection
	db, err := database.InitDB()
	if err != nil {
		log.Fatal("Failed to connect to database:", err)
	}
	defer db.Close()

	// Initialize handlers
	h := handlers.NewHandler(db)

	// Setup router
	r := mux.NewRouter()

	// Middleware
	r.Use(middleware.Logging)
	r.Use(middleware.CORS)

	// API routes
	api := r.PathPrefix("/api/v1").Subrouter()

	// Health check
	api.HandleFunc("/health", handlers.HealthCheck).Methods("GET")

	// Property Owner routes
	api.HandleFunc("/property-owners", h.CreatePropertyOwner).Methods("POST")
	api.HandleFunc("/property-owners/{id}", h.GetPropertyOwner).Methods("GET")
	api.HandleFunc("/property-owners/{id}/verify", h.VerifyPropertyOwner).Methods("POST")

	// Guest routes
	api.HandleFunc("/guests", h.CreateGuest).Methods("POST")
	api.HandleFunc("/guests/verify", h.VerifyGuest).Methods("POST")
	api.HandleFunc("/guests/{id}", h.GetGuest).Methods("GET")

	// Property/Unit routes
	api.HandleFunc("/properties", h.CreateProperty).Methods("POST")
	api.HandleFunc("/properties/{id}", h.GetProperty).Methods("GET")
	api.HandleFunc("/properties", h.ListProperties).Methods("GET")
	api.HandleFunc("/properties/{id}/safety-score", h.GetPropertySafetyScore).Methods("GET")

	// Building routes
	api.HandleFunc("/buildings", h.CreateBuilding).Methods("POST")
	api.HandleFunc("/buildings/{buildingId}/properties", h.GetBuildingProperties).Methods("GET")
	api.HandleFunc("/buildings/{buildingId}/compliance", h.GetBuildingCompliance).Methods("GET")

	// Booking routes
	api.HandleFunc("/bookings", h.CreateBooking).Methods("POST")

	// Access Control routes
	api.HandleFunc("/access/generate-code", h.GenerateAccessCode).Methods("POST")
	api.HandleFunc("/access/log", h.LogAccess).Methods("POST")
	api.HandleFunc("/access/history/{propertyId}", h.GetAccessHistory).Methods("GET")

	// Emergency routes
	api.HandleFunc("/emergency/panic", h.HandlePanicButton).Methods("POST")
	api.HandleFunc("/emergency/alerts", h.GetAlerts).Methods("GET")

	// Safety Rating routes
	api.HandleFunc("/safety-ratings", h.CreateSafetyRating).Methods("POST")

	// Start server
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	log.Printf("Server starting on port %s", port)
	log.Fatal(http.ListenAndServe(":"+port, r))
}

