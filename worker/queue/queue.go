// worker/queue/queue.go
package queue

import (
	"fmt"
	"log"
	"os"
	"time"

	"github.com/streadway/amqp"
)

const (
    defaultHost     = "localhost"
    defaultPort     = "5672"
    defaultUser     = "guest"
    defaultPassword = "guest"
)

func ConnectQueue() (*amqp.Connection, *amqp.Channel, error) {
	// Get RabbitMQ connection details from environment variables
	host := getEnvOrDefault("RABBITMQ_HOST", defaultHost)
	port := getEnvOrDefault("RABBITMQ_PORT", defaultPort)
	user := getEnvOrDefault("RABBITMQ_USER", defaultUser)
	password := getEnvOrDefault("RABBITMQ_PASSWORD", defaultPassword)

	// Build the AMQP URL
	url := fmt.Sprintf("amqp://%s:%s@%s:%s/", user, password, host, port)

	var conn *amqp.Connection
	var ch *amqp.Channel
	var err error

	// Retry connecting to RabbitMQ
	for i := 1; i <= 3; i++ {
		conn, err = amqp.Dial(url)
		if err == nil {
			ch, err = conn.Channel()
			if err == nil {
				_, err = ch.QueueDeclare(
					"job_queue", // Queue name
					true,        // Durable
					false,       // Delete when unused
					false,       // Exclusive
					false,       // No-wait
					nil,         // Arguments
				)
				if err == nil {
					return conn, ch, nil // Successfully connected and declared queue
				}
			}
		}
		log.Printf("RabbitMQ connection failed (attempt %d/3): %v", i, err)
		time.Sleep(3 * time.Second) // Wait before retrying
	}

	return nil, nil, fmt.Errorf("failed to connect to RabbitMQ after retries: %v", err)
}

// Helper function to get environment variable with default fallback
func getEnvOrDefault(key, defaultValue string) string {
    if value := os.Getenv(key); value != "" {
        return value
    }
    return defaultValue
}