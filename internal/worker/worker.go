// package cmd

// import (
// 	"fmt"
// 	"os/exec"
// 	"sync"
// 	"time"

// 	"queuectl/internal/job"
// )

// // Manager handles background worker routines
// type Manager struct {
// 	count   int
// 	wg      sync.WaitGroup
// 	stopCh  chan struct{}
// 	stopped bool
// }

// // NewManager creates a new worker manager
// func NewManager(count int) *Manager {
// 	return &Manager{
// 		count:  count,
// 		stopCh: make(chan struct{}),
// 	}
// }

// // Start launches all workers
// func (m *Manager) Start() {
// 	for i := 0; i < m.count; i++ {
// 		m.wg.Add(1)
// 		go m.workerLoop(i + 1)
// 	}
// }

// // Stop gracefully shuts down all workers
// func (m *Manager) Stop() {
// 	if m.stopped {
// 		return
// 	}
// 	close(m.stopCh)
// 	m.wg.Wait()
// 	m.stopped = true
// }

// // workerLoop continuously processes jobs
// func (m *Manager) workerLoop(id int) {
// 	defer m.wg.Done()
// 	fmt.Printf("👷 Worker-%d started.\n", id)

// 	for {
// 		select {
// 		case <-m.stopCh:
// 			fmt.Printf("👋 Worker-%d stopping.\n", id)
// 			return
// 		default:
// 			jobs, err := job.LoadJobs()
// 			if err != nil {
// 				time.Sleep(2 * time.Second)
// 				continue
// 			}

// 			var current *job.Job
// 			for i := range jobs {
// 				if jobs[i].State == "pending" {
// 					current = &jobs[i]
// 					break
// 				}
// 			}

// 			if current == nil {
// 				time.Sleep(1 * time.Second)
// 				continue
// 			}

// 			// Mark job as processing
// 			current.State = "processing"
// 			current.UpdatedAt = time.Now().UTC()
// 			_ = job.UpdateJob(*current)

// 			fmt.Printf("⚙️  Worker-%d executing job '%s' → %s\n", id, current.ID, current.Command)

// 			cmd := exec.Command("bash", "-c", current.Command)
// 			err = cmd.Run() // use Run instead of Output to avoid unused output variable

// 			if err != nil {
// 				current.Attempts++
// 				current.ErrorMsg = err.Error()

// 				if current.Attempts > current.MaxRetries {
// 					current.State = "dead"
// 					_ = job.SaveDLQ(*current)
// 					fmt.Printf("💀 Job '%s' moved to DLQ after %d attempts\n", current.ID, current.Attempts)
// 				} else {
// 					current.State = "pending"
// 					backoff := time.Duration(1<<current.Attempts) * time.Second // exponential backoff
// 					fmt.Printf("❌ Job '%s' failed, retrying in %v (attempt %d/%d)\n", current.ID, backoff, current.Attempts, current.MaxRetries)
// 					time.Sleep(backoff)
// 				}

// 				current.UpdatedAt = time.Now().UTC()
// 				_ = job.UpdateJob(*current)

// 			} else {
// 				current.State = "completed"
// 				current.ErrorMsg = ""
// 				current.UpdatedAt = time.Now().UTC()
// 				_ = job.UpdateJob(*current)
// 				fmt.Printf("✅ Job '%s' completed successfully.\n", current.ID)
// 			}

// 			time.Sleep(500 * time.Millisecond)
// 		}
// 	}
// }

package worker

import (
	"fmt"
	"math"
	"os/exec"
	"sync"
	"time"

	"queuectl/internal/job"
)

const baseBackoff = 2 // base delay for exponential backoff

// Manager handles background worker routines
type Manager struct {
	count   int
	wg      sync.WaitGroup
	stopCh  chan struct{}
	stopped bool
}

// NewManager creates a new worker manager
func NewManager(count int) *Manager {
	return &Manager{
		count:  count,
		stopCh: make(chan struct{}),
	}
}

// Start launches all workers
func (m *Manager) Start() {
	for i := 0; i < m.count; i++ {
		m.wg.Add(1)
		go m.workerLoop(i + 1)
	}
}

// Stop gracefully shuts down all workers
func (m *Manager) Stop() {
	if m.stopped {
		return
	}
	close(m.stopCh)
	m.wg.Wait()
	m.stopped = true
}

// workerLoop continuously processes jobs
func (m *Manager) workerLoop(id int) {
	defer m.wg.Done()
	fmt.Printf("👷 Worker-%d started.\n", id)

	for {
		select {
		case <-m.stopCh:
			fmt.Printf("👋 Worker-%d stopping.\n", id)
			return
		default:
			jobs, err := job.LoadJobs()
			if err != nil || len(jobs) == 0 {
				time.Sleep(2 * time.Second)
				continue
			}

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

			fmt.Printf("⚙️  Worker-%d executing job '%s' → %s\n", id, current.ID, current.Command)
			current.State = "processing"
			current.UpdatedAt = time.Now().UTC()
			_ = job.UpdateJob(*current)

			cmd := exec.Command("bash", "-c", current.Command)
			_, err = cmd.Output()

			if err != nil {
				current.Attempts++
				fmt.Printf("❌ Job '%s' failed (attempt %d/%d): %v\n",
					current.ID, current.Attempts, current.MaxRetries, err)

				if current.Attempts < current.MaxRetries {
					backoff := int(math.Pow(baseBackoff, float64(current.Attempts)))
					fmt.Printf("⏳ Retrying job '%s' after %d seconds...\n", current.ID, backoff)
					current.State = "pending"
					current.ErrorMsg = err.Error()
					current.UpdatedAt = time.Now().UTC()
					_ = job.UpdateJob(*current)
					time.Sleep(time.Duration(backoff) * time.Second)
				} else {
					fmt.Printf("💀 Job '%s' permanently failed — moving to DLQ.\n", current.ID)
					current.State = "dead"
					current.ErrorMsg = err.Error()
					current.UpdatedAt = time.Now().UTC()
					_ = job.UpdateJob(*current)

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
