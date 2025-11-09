package cmd

import (
	"fmt"
	"math"
	"os/exec"
	"sync"
	"time"

	"queuectl/internal/job"

	"github.com/spf13/cobra"
)

// ------------------------------------
// 🧩 CLI Command Definition
// ------------------------------------
var workerCmd = &cobra.Command{
	Use:   "worker",
	Short: "Start worker(s) to process queued jobs",
	Run: func(cmd *cobra.Command, args []string) {
		fmt.Println("🚀 Starting worker(s)...")
		manager := NewManager(2) // You can change worker count here
		manager.Start()

		// Keep running until manual stop (Ctrl+C)
		select {}
	},
}

// ------------------------------------
// 👷 Worker Manager Logic
// ------------------------------------
type Manager struct {
	count   int
	wg      sync.WaitGroup
	stopCh  chan struct{}
	stopped bool
}

// Create a new worker manager
func NewManager(count int) *Manager {
	return &Manager{
		count:  count,
		stopCh: make(chan struct{}),
	}
}

// Start all workers
func (m *Manager) Start() {
	for i := 0; i < m.count; i++ {
		m.wg.Add(1)
		go m.workerLoop(i + 1)
	}
}

// Gracefully stop workers
func (m *Manager) Stop() {
	if m.stopped {
		return
	}
	close(m.stopCh)
	m.wg.Wait()
	m.stopped = true
}

const defaultBackoff = 2 // base exponential retry factor

func (m *Manager) workerLoop(id int) {
	defer m.wg.Done()
	fmt.Printf("👷 Worker-%d started.\n", id)

	for {
		select {
		case <-m.stopCh:
			fmt.Printf("👋 Worker-%d stopping.\n", id)
			return
		default:
			jobs, _ := job.LoadJobs()

			// Find a pending job
			var current *job.Job
			for i := range jobs {
				if jobs[i].State == "pending" {
					current = &jobs[i]
					break
				}
			}

			if current == nil {
				time.Sleep(2 * time.Second)
				continue
			}

			fmt.Printf("⚙️  Worker-%d processing job: %s\n", id, current.ID)

			current.State = "processing"
			current.UpdatedAt = time.Now().UTC()
			_ = job.UpdateJob(*current)

			cmd := exec.Command("bash", "-c", current.Command)
			err := cmd.Run()

			if err != nil {
				current.Attempts++
				fmt.Printf("❌ Job '%s' failed (attempt %d/%d): %v\n",
					current.ID, current.Attempts, current.MaxRetries, err)

				if current.Attempts < current.MaxRetries {
					backoff := int(math.Pow(defaultBackoff, float64(current.Attempts)))
					current.State = "pending"
					current.ErrorMsg = err.Error()
					current.UpdatedAt = time.Now().UTC()
					_ = job.UpdateJob(*current)
					fmt.Printf("⏳ Retrying in %d seconds...\n", backoff)
					time.Sleep(time.Duration(backoff) * time.Second)
				} else {
					fmt.Printf("💀 Job '%s' moved to DLQ after max retries.\n", current.ID)
					current.State = "dead"
					current.ErrorMsg = err.Error()
					current.UpdatedAt = time.Now().UTC()
					_ = job.UpdateJob(*current)
					_ = job.AddToDLQ(*current)
				}
			} else {
				fmt.Printf("✅ Job '%s' completed successfully.\n", current.ID)
				current.State = "completed"
				current.ErrorMsg = ""
				current.UpdatedAt = time.Now().UTC()
				_ = job.UpdateJob(*current)
			}

			time.Sleep(1 * time.Second)
		}
	}
}
