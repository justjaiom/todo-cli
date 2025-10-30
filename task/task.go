package task

import (
	"fmt"
	"strconv"
	"strings"
)

type Task struct {
	ID        int    `json:"id"`
	Title     string `json:"title"`
	Completed bool   `json:"completed"`
}

func AddTask(args []string) {
	if len(args) == 0 {
		fmt.Println("Input a task description")
		return
	}
	title := strings.Join(args, " ")
	tasks, _ := loadTasks()

	newTask := Task{
		ID:        len(tasks) + 1,
		Title:     title,
		Completed: false,
	}
	tasks = append(tasks, newTask)
	saveTasks(tasks)
	fmt.Println("Task added:", title)
}

func ListTasks() {
	tasks, _ := loadTasks()
	if len(tasks) == 0 {
		fmt.Println("No tasks found")
		return
	}

	fmt.Println("To-Do List:")
	for _, t := range tasks {
		status := "[ ]"
		if t.Completed {
			status = "[x]"
		}
		fmt.Printf("%d. %s %s\n", t.ID, status, t.Title)
	}
}

func MarkDone(args []string) {
	if len(args) == 0 {
		fmt.Println("Provide a task number")
		return
	}
	id, err := strconv.Atoi(args[0])
	if err != nil {
		fmt.Println("Invalid task number")
		return
	}

	tasks, _ := loadTasks()
	for i := range tasks {
		if tasks[i].ID == id {
			tasks[i].Completed = true
			saveTasks(tasks)
			fmt.Printf("Task marked as complete: %s\n", tasks[i].Title)
			return
		}
	}
	fmt.Println("Task not found")
}

func DeleteTask(args []string) {
	if len(args) == 0 {
		fmt.Println("Provide a task number")
		return
	}
	id, err := strconv.Atoi(args[0])
	if err != nil {
		fmt.Println("Invalid task number")
		return
	}

	tasks, _ := loadTasks()
	newTasks := []Task{}
	found := false

	for _, t := range tasks {
		if t.ID != id {
			newTasks = append(newTasks, t)
		} else {
			found = true
			fmt.Printf("Deleted: %s\n", t.Title)
		}
	}
	if !found {
		fmt.Println("Task not found")
		return
	}

	// Reassign IDs
	for i := range newTasks {
		newTasks[i].ID = i + 1
	}
	saveTasks(newTasks)
}
