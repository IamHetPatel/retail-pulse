package handlers

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"retail-pulse-kc/api-server/db"
	"retail-pulse-kc/worker/queue"
	"strconv"
	"time"

	"github.com/streadway/amqp"
)

func SubmitJob(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Count  int `json:"count"`
		Visits []struct {
			StoreID   string   `json:"store_id"`
			ImageURLs []string `json:"image_url"`
		} `json:"visits"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request", http.StatusBadRequest)
		return
	}

	if len(req.Visits) != req.Count {
		http.Error(w, "Mismatch between count and visits", http.StatusBadRequest)
		return
	}
	// Validate all store IDs
	for _, v := range req.Visits {
		if !db.IsValidStore(v.StoreID) {
			http.Error(w, fmt.Sprintf("Invalid store_id: %s", v.StoreID), http.StatusBadRequest)
			return
		}
	}
	// Create a new job in the database
	job := db.Job{
		Status:     "ongoing",
		VisitCount: req.Count,
	}
	db.DB.Create(&job)

	// Create visits and enqueue the job
	for _, v := range req.Visits {
		visit := db.Visit{
			JobID:   job.ID,
			StoreID: v.StoreID,
			Status:  "pending",
		}
		db.DB.Create(&visit)

		for _, url := range v.ImageURLs {
			image := db.Image{
				VisitID: visit.ID,
				URL:     url,
				Status:  "pending",
			}
			db.DB.Create(&image)
		}
	}

	jobIDStr := strconv.Itoa(int(job.ID))

	// Push the job ID to RabbitMQ
	var conn *amqp.Connection
    var ch *amqp.Channel
    var err error

    // Add retry logic
    for retries := 0; retries < 3; retries++ {
        conn, ch, err = queue.ConnectQueue()
        if err == nil {
            break
        }
        log.Printf("Failed to connect to RabbitMQ (attempt %d/3): %v", retries+1, err)
        time.Sleep(time.Second * 5) // Wait 5 seconds before retrying
    }

    if err != nil {
        log.Fatalf("Failed to connect to RabbitMQ after 3 attempts: %v", err)
    }

    defer func() {
        ch.Close()
        conn.Close()
    }()

    log.Println("Successfully connected to RabbitMQ")

	err = ch.Publish(
		"",          // Exchange
		"job_queue", // Routing key
		false,       // Mandatory
		false,       // Immediate
		amqp.Publishing{
			ContentType: "text/plain",
			Body:        []byte(jobIDStr),
		},
	)
	if err != nil {
		http.Error(w, "Failed to enqueue job", http.StatusInternalServerError)
		return
	}
	fmt.Printf("Submitted job with ID: %d\n", job.ID)
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(map[string]interface{}{"job_id": job.ID})
}
