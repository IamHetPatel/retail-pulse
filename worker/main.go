package main

import (
	"log"
	"retail-pulse-kc/worker/db"
	"retail-pulse-kc/worker/processor"
	"retail-pulse-kc/worker/queue"
	"time"

	"github.com/streadway/amqp"
)

func main() {
	// Initialize the database
	if err := db.InitDB(); err != nil {
		log.Fatalf("Failed to initialize database: %v", err)
	}

	// Connect to RabbitMQ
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

	// Start consuming messages
	msgs, err := ch.Consume(
		"job_queue",
		"",
		true,
		false,
		false,
		false,
		nil,
	)
	if err != nil {
		log.Fatalf("Failed to consume messages: %v", err)
	}

	log.Println("Worker is running...")

	// Process each job message
	for msg := range msgs {
		jobID := string(msg.Body)
		go processor.ProcessJob(jobID)
	}
}
