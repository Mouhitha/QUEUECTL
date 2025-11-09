package cmd

import (
	"fmt"

	"queuectl/internal/job"

	"github.com/spf13/cobra"
)

var dlqCmd = &cobra.Command{
	Use:   "dlq",
	Short: "Manage Dead Letter Queue",
	Long:  "View and retry jobs in the Dead Letter Queue (DLQ).",
}

var dlqListCmd = &cobra.Command{
	Use:   "list",
	Short: "List all jobs in the DLQ",
	RunE: func(cmd *cobra.Command, args []string) error {
		dlq, err := job.LoadDLQ()
		if err != nil {
			return fmt.Errorf("failed to load DLQ: %v", err)
		}
		if len(dlq) == 0 {
			fmt.Println("DLQ is empty ✅")
			return nil
		}
		fmt.Println("💀 Dead Letter Queue:")
		for i, j := range dlq {
			fmt.Printf("%d. %s | command: %s | attempts: %d | error: %s\n", i+1, j.ID, j.Command, j.Attempts, j.ErrorMsg)
		}
		return nil
	},
}

var dlqRetryCmd = &cobra.Command{
	Use:   "retry [job-id]",
	Short: "Retry a job from the DLQ",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		id := args[0]
		dlq, err := job.LoadDLQ()
		if err != nil {
			return fmt.Errorf("failed to load DLQ: %v", err)
		}

		var jobToRetry *job.Job
		for i := range dlq {
			if dlq[i].ID == id {
				jobToRetry = &dlq[i]
				break
			}
		}

		if jobToRetry == nil {
			return fmt.Errorf("job '%s' not found in DLQ", id)
		}

		// Reset job state for retry
		jobToRetry.State = "pending"
		jobToRetry.Attempts = 0
		jobToRetry.ErrorMsg = ""

		if err := job.SaveJob(*jobToRetry); err != nil {
			return fmt.Errorf("failed to enqueue job: %v", err)
		}

		// Remove from DLQ
		if err := job.RemoveFromDLQ(id); err != nil {
			return fmt.Errorf("failed to remove job from DLQ: %v", err)
		}

		fmt.Printf("✅ Job '%s' retried from DLQ\n", id)
		return nil
	},
}

func init() {
	dlqCmd.AddCommand(dlqListCmd)
	dlqCmd.AddCommand(dlqRetryCmd)
	rootCmd.AddCommand(dlqCmd)
}
