package cmd

import (
	"encoding/json"
	"fmt"
	"time"

	"queuectl/internal/job"

	"github.com/spf13/cobra"
)

var enqueueCmd = &cobra.Command{
	Use:   "enqueue [job-json]",
	Short: "Add a new job to the queue",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		job.EnsureDataDir()

		var j job.Job
		if err := json.Unmarshal([]byte(args[0]), &j); err != nil {
			return fmt.Errorf("invalid job JSON: %v", err)
		}

		if j.ID == "" {
			j.ID = fmt.Sprintf("job-%d", time.Now().UnixNano())
		}
		if j.State == "" {
			j.State = "pending"
		}
		if j.MaxRetries == 0 {
			j.MaxRetries = 3
		}

		j.CreatedAt = time.Now().UTC()
		j.UpdatedAt = j.CreatedAt

		if err := job.SaveJob(j); err != nil {
			return fmt.Errorf("failed to save job: %v", err)
		}

		fmt.Printf("✅ Job '%s' enqueued successfully.\n", j.ID)
		return nil
	},
}

func init() {
	rootCmd.AddCommand(enqueueCmd)
}
