# Retail Pulse Backend Service

A scalable backend service for managing and processing store visit images using Go, Docker and asynchronous processing with RabbitMQ.

## Features

- **Asynchronous Job Processing**: Queue-based architecture using RabbitMQ ensures jobs are processed independently of the API server.
- **Decoupled Architecture**: Heavy tasks like image processing are handled by a separate worker service. This setup makes scaling super simple—add more workers independently of the API server based on load.
- **Store Visit Management**: Submit and track multiple store images submissions.
- **Automated Validation**: Built-in store ID validity check with the `store_master` sheet.
- **Real-time Status Updates**: Check the status of jobs with detailed responses at any point.
- **Error Handling**: Jobs automatically retry in RabbitMQ if an issue occurs.
- **Scalable Architecture**: Independent scaling of workers and API server for efficient resource utilization.

---


## Deployment

- **Live API**: [http://hetpatel.us.to/api/]
- **Postman Documentation**: [Published Postman Collection](https://documenter.getpostman.com/view/19275077/2sAYBPmEjZ)

--- 

## Workflow Diagram
![alt text](image-1.png)

---

## Sequence Diagram
![alt text](image-2.png)

---

## Component Architecture Diagram
![alt text](image.png)

---

## Prerequisites (Assumed to be installed)

- Go 1.20 or higher
- RabbitMQ
- Docker and Docker Compose (for containerized deployment)

## Installation

### Option 1: Local environment Setup

1. **Start RabbitMQ**
   ```bash
   docker run -d --name rabbitmq -p 5672:5672 -p 15672:15672 rabbitmq:management
   ```

2. **Go to project root directory and install dependencies**
   ```bash
   cd retail-pulse
   go mod tidy
   ```

3. **Start both Services**
   ```bash
   # Terminal 1: API Server
   go run api-server/main.go

   # Terminal 2: Worker Process
   go run worker/main.go
   ```

### Option 2: Docker Setup

1. **Build and Run**
   ```bash
   cd retail-pulse
   docker-compose up --build
   ```
This will start both services in separate containers.
---

## API Reference

### Submit Job

```http
POST http://localhost:8080/api/submit
```

**Request Body**
```json
{
   "count": 1,
   "visits": [
      {
         "store_id": "RP00001",
         "image_url": [
            "https://www.gstatic.com/webp/gallery/1.jpg"
         ]
      }
   ]
}
```

**Response**
```json
{
    "job_id": 1
}
```

### Get Job Status

```http
GET /api/status?jobid=1
```

**Success Response**
```json
{
    "ID": 1,
    "Status": "completed",
    "Retries": 0,
    "VisitCount": 1,
    "Visits": [
        {
            "ID": 1,
            "JobID": 1,
            "StoreID": "RP00001",
            "Status": "processed",
            "Images": [
                {
                    "ID": 1,
                    "VisitID": 1,
                    "URL": "https://www.gstatic.com/webp/gallery/1.jpg",
                    "Perimeter": 1836,
                    "Status": "processed",
                    "Error": ""
                }
            ]
        }
    ]
}
```

## Testing using Curl, or Postman (Curl commands below)

Submit a test job:
```bash
curl -X POST http://localhost:8080/api/submit \
  -H "Content-Type: application/json" \
  -d '{
    "count": 1,
    "visits": [
        {
            "store_id": "RP00001",
            "image_url": ["https://www.gstatic.com/webp/gallery/2.jpg"]
        }
    ]
}'
```

Check job status:
```bash
curl http://localhost:8080/api/status?jobid=1
```

## Development Environment

- **OS**: macOS Sequoia 15.1
- **IDE**: VS Code
- **Hardware**: 8-core CPU, 8 GB RAM
- **Tools**:
  - RabbitMQ for message queuing
  - SQLite for data storage
  - Docker for containerization

## Future Improvements

**Let’s talk about making this system even more efficient in the future.**

Currently, if the same image is submitted multiple times, it’s set to be reprocessed each time. While this works, it’s not the smartest way to handle things as it can be inefficient for large scales. Here’s how I think we can optimize:

1. **URL Matching:**
      Before processing an image, we check if the same URL already exists in our database.
      If it does, we'll reuse the stored computed data ( here it's the perimeter ) instead of recalculating it.
      
2. **SHA-256 Hashing:**
      But, what if two different URLs point to the same image? This can happen if the same image is uploaded under different links.
      To solve this, we can compute the SHA-256 hash of each image and since hashing gives us a unique fingerprint for every image, letting us detect duplicates even if the URLs differ.
      This way, we save computing time and make the system smarter. These optimizations add up in the savings a big amount over large amounts like thousands of images.


## RabbitMQ Management

Access the RabbitMQ management interface at http://localhost:15672
- Username: guest
- Password: guest

--- 
---