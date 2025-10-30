# To-Do CLI

A simple command-line To-Do list manager built in Go using [Cobra](https://github.com/spf13/cobra).  
Manage your tasks efficiently from the terminal with add, list, complete, and delete functionality.

---

## Features

- ✅ Add new tasks
- 📋 List all tasks with status indicators
- ✔️ Mark tasks as complete
- 🗑️ Delete tasks
- 💾 Persistent storage (tasks saved in a local JSON file)
- 🚀 Built with Cobra for easy command parsing and automatic help messages

---

## Installation

### Prerequisites
- Go 1.18 or higher

### Steps

1. **Clone the repository:**
```bash
   git clone https://github.com/yourusername/todo-cli.git
   cd todo-cli
```

2. **Install dependencies:**
```bash
   go mod tidy
```

3. **Build the binary:**
```bash
   go build -o todo
```

4. **(Optional) Install globally:**
```bash
   # On Linux/macOS
   sudo mv todo /usr/local/bin/
   
   # On Windows, add the binary location to your PATH
```

---

## Usage

### Add a Task
```bash
./todo add "Finish Go project"
./todo add "Buy groceries"
```

### List All Tasks
```bash
./todo list
```

**Example output:**
```
1. [ ] Finish Go project
2. [ ] Buy groceries
```

### Mark Task as Complete
```bash
./todo done 1
```

**Example output:**
```
1. [✓] Finish Go project
2. [ ] Buy groceries
```

### Delete a Task
```bash
./todo delete 2
```

### Get Help
```bash
./todo help
./todo add --help
```



## Dependencies

- **Go 1.18+**
- **[Cobra](https://github.com/spf13/cobra)** - CLI framework

### Install Cobra CLI:
```bash
go install github.com/spf13/cobra-cli@latest
```

---

## Development

### Running without building
```bash
go run main.go add "Test task"
go run main.go list
```

### Adding new commands
```bash
cobra-cli add <command-name>
```

## Acknowledgments

- Built with [Cobra](https://github.com/spf13/cobra) by spf13
---

## Future Additions

- [ ] Add task priorities
- [ ] Add due dates
- [ ] Search and filter tasks
- [ ] Export tasks to CSV/Markdown
- [ ] Color-coded output

---

**Happy task managing! 🎯**