package cmd

import (
	"todo-cli/task"
	"github.com/spf13/cobra"
)

var doneCmd = &cobra.Command{
	Use:   "done [task number]",
	Short: "Mark a task as complete",
	Args:  cobra.MinimumNArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		task.MarkDone(args)
	},
}

func init() {
	rootCmd.AddCommand(doneCmd)
}
