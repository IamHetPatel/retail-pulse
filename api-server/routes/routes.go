package routes

import (
	"retail-pulse-kc/api-server/handlers"

	"github.com/gorilla/mux"
)

func SetupRoutes() *mux.Router {
	router := mux.NewRouter()

	router.HandleFunc("/api/submit", handlers.SubmitJob).Methods("POST")
	router.HandleFunc("/api/status", handlers.GetJobStatus).Methods("GET")

	return router
}
