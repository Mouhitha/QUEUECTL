
 Overview

`QueueCTL` is a CLI-based **background job queue system** implemented in Go.  
It handles:
- Job creation and execution
- Multi-worker parallel processing
- Automatic retries with **exponential backoff**
- **Dead Letter Queue (DLQ)** for failed jobs
- Persistent storage (JSON files)
- Configurable retry and backoff settings
- Clean CLI interface (built using Cobra)

This project demonstrates concurrency, error handling, and CLI design in Go.

 Quick Commands

Run with `go run` (development) or compiled binary (production).

```bash
# Enqueue a new job
go run main.go enqueue '{"id":"job1","command":"echo Hello"}'

# Start workers
go run main.go worker start --count 2

# List jobs by state
go run main.go list --state pending

# View overall status
go run main.go status

# View and retry DLQ jobs
go run main.go dlq list
go run main.go dlq retry job1

# Configuration management
go run main.go config show
go run main.go config set max-retries 5
go run main.go config set backoff-base 2
#####

#####

2.setup:
# Clone repository
git clone github..
cd queuectl

# Install dependencies
go mod tidy

# Run CLI
go run main.go --help
####

####
3. ARCHITECTURE OVERVIEW
Components

Job Manager: Handles job creation, persistence, and updates in JSON.

Worker Manager: Spawns worker goroutines that continuously poll for pending jobs.

Retry Mechanism: Uses exponential backoff (2^n seconds) for failed jobs.

Dead Letter Queue (DLQ): Stores jobs that exceed max retry attempts.

Job Lifecycle

pending → Added but not processed

processing → Being executed by a worker

completed → Successfully executed

dead → Failed after max retries, moved to DLQ

PROJECT STRUCTURE:
queuectl/
├── cmd/                 # CLI commands (enqueue, worker, dlq, list, config)
├── internal/
│   └── job/             # Core logic for job storage, retry, DLQ, config
├── data/                # JSON data (jobs.json, dlq.json, config.json)
├── main.go
├── go.mod
└── README.md

JOB STRUCTURE
{
  "id": "job1",
  "command": "echo Hello",
  "state": "pending",
  "attempts": 0,
  "max_retries": 3,
  "created_at": "2025-11-04T10:30:00Z",
  "updated_at": "2025-11-04T10:30:00Z"
}
#####

#####
4.ASSUMPTIONS AND TRADEOFFS:
Persistence: Uses JSON files (data/jobs.json) for simplicity instead of a database.

Parallelism: Worker count is configurable but currently static.

Command Execution: Runs shell commands using bash -c; sandboxing not implemented.

Fault Tolerance: Simple exponential backoff retry logic without distributed locking.

Goal: Prioritize simplicity and readability for learning, not production-scale deployment.
####

####
5. Testing Instructions
Manual Testing
Add a few jobs:
./queuectl add "ls -la"
./queuectl add "sleep 3 && echo done"
./queuectl add "invalidcommand"


Start workers:
./queuectl worker start

Check job status:
./queuectl list

Check DLQ for failed jobs:
./queuectl dlq list

####