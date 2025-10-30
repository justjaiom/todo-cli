package cmd

import (
	"todo-cli/task"
	"github.com/spf13/cobra"
)

var deleteCmd = &cobra.Command{
	Use:   "delete [task number]",
	Short: "Delete a task",
	Args:  cobra.MinimumNArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		task.DeleteTask(args)
	},
}

func init() {
	rootCmd.AddCommand(deleteCmd)
}
