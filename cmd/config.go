package cmd

import (
	"fmt"
	"queuectl/internal/job"
	"strconv"

	"github.com/spf13/cobra"
)

var configCmd = &cobra.Command{
	Use:   "config",
	Short: "Manage queue configuration",
}

var configShowCmd = &cobra.Command{
	Use:   "show",
	Short: "Show current configuration",
	RunE: func(cmd *cobra.Command, args []string) error {
		cfg, err := job.LoadConfig()
		if err != nil {
			return err
		}
		fmt.Printf("📦 Current Configuration:\nMaxRetries: %d\nBackoffBase: %.2f\n", cfg.MaxRetries, cfg.BackoffBase)
		return nil
	},
}

var configSetCmd = &cobra.Command{
	Use:   "set <maxRetries> <backoffBase>",
	Short: "Set queue configuration parameters",
	Args:  cobra.ExactArgs(2),
	RunE: func(cmd *cobra.Command, args []string) error {
		maxRetries, err := strconv.Atoi(args[0])
		if err != nil {
			return fmt.Errorf("invalid maxRetries value")
		}

		backoff, err := strconv.ParseFloat(args[1], 64)
		if err != nil {
			return fmt.Errorf("invalid backoffBase value")
		}

		cfg := job.Config{
			MaxRetries:  maxRetries,
			BackoffBase: backoff,
		}
		if err := job.SaveConfig(cfg); err != nil {
			return err
		}
		fmt.Println("✅ Configuration saved successfully.")
		return nil
	},
}

func init() {
	configCmd.AddCommand(configShowCmd, configSetCmd)
	rootCmd.AddCommand(configCmd)
}
