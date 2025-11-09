package cmd

import (
	"os"

	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:   "queuectl",
	Short: "QueueCTL is a simple job queue manager with DLQ and retry logic",
	Long:  `QueueCTL helps enqueue, list, retry, and process jobs with a Dead Letter Queue (DLQ) mechanism.`,
}

func Execute() {
	if err := rootCmd.Execute(); err != nil {
		os.Exit(1)
	}
}

func init() {
	// Register all subcommands here
	rootCmd.AddCommand(enqueueCmd)
	rootCmd.AddCommand(listCmd)
	rootCmd.AddCommand(statusCmd)
	rootCmd.AddCommand(retryCmd)
	rootCmd.AddCommand(workerCmd) // 👈 Add this line
}
