package cmd

import (
	"todo-cli/task"
	"github.com/spf13/cobra"
)

var addCmd = &cobra.Command{
	Use:   "add [task]",
	Short: "Add a new task",
	Args:  cobra.MinimumNArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		task.AddTask(args)
	},
}

func init() {
	rootCmd.AddCommand(addCmd)
}
