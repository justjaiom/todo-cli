package cmd

import (
	"todo-cli/task"
	"github.com/spf13/cobra"
)

var listCmd = &cobra.Command{
	Use:   "list",
	Short: "List all tasks",
	Run: func(cmd *cobra.Command, args []string) {
		task.ListTasks()
	},
}

func init() {
	rootCmd.AddCommand(listCmd)
}
