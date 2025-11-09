package cmd

import (
	"fmt"
	"queuectl/internal/job"

	"github.com/spf13/cobra"
)

var retryCmd = &cobra.Command{
	Use:   "retry",
	Short: "Retry all jobs from the Dead Letter Queue (DLQ)",
	Long:  "Moves all jobs from the Dead Letter Queue (DLQ) back to the main job queue for reprocessing.",
	RunE: func(cmd *cobra.Command, args []string) error {
		job.EnsureDataDir()

		dlqJobs, err := job.LoadDLQ()
		if err != nil {
			return fmt.Errorf("failed to load DLQ: %v", err)
		}

		if len(dlqJobs) == 0 {
			fmt.Println("💤 DLQ is empty — nothing to retry.")
			return nil
		}

		for _, j := range dlqJobs {
			j.State = "pending"
			j.Attempts = 0
			j.ErrorMsg = ""
			if err := job.SaveJob(j); err != nil {
				fmt.Printf("⚠️  Failed to move job '%s' back to queue: %v\n", j.ID, err)
				continue
			}
		}

		if err := job.ClearDLQ(); err != nil {
			return fmt.Errorf("failed to clear DLQ: %v", err)
		}

		fmt.Printf("\n✅ Retried %d job(s) from DLQ.\n", len(dlqJobs))
		return nil
	},
}

func init() {
	rootCmd.AddCommand(retryCmd)
}
