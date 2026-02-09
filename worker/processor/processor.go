package processor

import (
	"fmt"
	"retail-pulse-kc/worker/db"
	"retail-pulse-kc/worker/utils"
	"strconv"
	"time"
	"math/rand"
)

func ProcessJob(jobID string) {
	fmt.Printf("Processing job: %s\n", jobID)

	// Parse jobID as an integer
	id, err := strconv.Atoi(jobID)
	if err != nil {
		fmt.Printf("Invalid job ID: %s\n", jobID)
		return
	}

	// Retrieve the job from the database
	var job db.Job
	if err := db.DB.Preload("Visits.Images").First(&job, id).Error; err != nil {
		fmt.Printf("Job not found: %s, error: %v\n", jobID, err)
		return
	}

	// Process visits and images
	for _, visit := range job.Visits {
		for _, image := range visit.Images {
			imageResult, err := utils.DownloadImage(image.URL)
			if err != nil {
				image.Status = "failed"
				image.Error = err.Error()
			} else {
				image.Status = "processed"
				image.Perimeter = 2 * (imageResult.Width + imageResult.Height)
				time.Sleep(time.Duration(rand.Intn(300)+100) * time.Millisecond)
			}
			db.DB.Save(&image)
		}
		visit.Status = "processed"
		db.DB.Save(&visit)
	}

	job.Status = "completed"
	db.DB.Save(&job)
	fmt.Printf("Completed job: %s\n", jobID)
}
