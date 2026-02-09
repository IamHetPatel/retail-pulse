package handlers

import (
	"encoding/json"
	"net/http"
	"retail-pulse-kc/api-server/db"
	"strconv"
)

func GetJobStatus(w http.ResponseWriter, r *http.Request) {
	jobIDStr := r.URL.Query().Get("jobid")
	jobID, err := strconv.Atoi(jobIDStr)
	if err != nil {
		http.Error(w, "Invalid job ID", http.StatusBadRequest)
		return
	}

	var job db.Job
	if err := db.DB.Preload("Visits.Images").First(&job, jobID).Error; err != nil {
		http.Error(w, "Job not found", http.StatusBadRequest)
		return
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(job)
}
