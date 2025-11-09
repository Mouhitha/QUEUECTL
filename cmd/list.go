package cmd

import (
	"fmt"

	"queuectl/internal/job"

	"github.com/spf13/cobra"
)

var listCmd = &cobra.Command{
	Use:   "list",
	Short: "List jobs by state",
	RunE: func(cmd *cobra.Command, args []string) error {
		state, _ := cmd.Flags().GetString("state")
		jobs, err := job.LoadJobs()
		if err != nil {
			return fmt.Errorf("failed to load jobs: %v", err)
		}

		count := 0
		for _, j := range jobs {
			if state == "" || j.State == state {
				fmt.Printf("ID: %s | Command: %s | State: %s | Attempts: %d\n", j.ID, j.Command, j.State, j.Attempts)
				count++
			}
		}

		if count == 0 {
			fmt.Printf("No jobs found for state '%s'\n", state)
		}
		return nil
	},
}

func init() {
	listCmd.Flags().String("state", "", "Filter jobs by state (pending, processing, completed, failed, dead)")
	rootCmd.AddCommand(listCmd)
}
