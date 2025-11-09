package cmd

import (
	"fmt"
	"queuectl/internal/job"

	"github.com/spf13/cobra"
)

var statusCmd = &cobra.Command{
	Use:   "status",
	Short: "Show all jobs and their current states",
	RunE: func(cmd *cobra.Command, args []string) error {
		job.EnsureDataDir()
		jobs, err := job.LoadJobs()
		if err != nil {
			return err
		}

		if len(jobs) == 0 {
			fmt.Println("No jobs found.")
			return nil
		}

		fmt.Println("🧾 Current Jobs:")
		for _, j := range jobs {
			fmt.Printf("- %s | %s | %s\n", j.ID, j.State, j.Command)
		}
		return nil
	},
}

func init() {
	rootCmd.AddCommand(statusCmd)
}
