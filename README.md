# 📝 Go CLI Task Manager

A simple command-line task management application built in Go. Perfect for learning Go fundamentals including structs, file I/O, JSON handling, and command-line interfaces.

## 🎯 What This Project Does

- Add tasks with descriptions
- List all tasks with status (pending/completed)
- Mark tasks as complete
- Delete tasks
- Persist tasks to a JSON file (survives program restarts)

## 🛠️ Technologies Used

- **Language:** Go 1.21+
- **Storage:** JSON file (`tasks.json`)
- **Standard Library Only:** No external dependencies!

## 📋 Prerequisites

- Go installed on your system (version 1.21 or higher)
- Basic terminal/command line knowledge
- Text editor or IDE (VS Code recommended)

## 🚀 Setup Instructions

### Step 1: Verify Go Installation

```bash
go version
```

Expected output: `go version go1.21.x` (or higher)

### Step 2: Clone or Download This Project

```bash
# If you have this as a repo
git clone <your-repo-url>
cd go-task-manager

# OR create manually
mkdir go-task-manager
cd go-task-manager
```

### Step 3: Initialize Go Module

```bash
go mod init task-manager
```

This creates a `go.mod` file that tracks your project's dependencies.

### Step 4: Create the Project File

Create a file named `main.go` and copy the code from the [Code Section](#-complete-code) below.

### Step 5: Run the Application

```bash
# Run directly (compiles and executes)
go run main.go

# OR build an executable first
go build -o taskmanager
./taskmanager  # On Linux/Mac
taskmanager.exe  # On Windows
```

## 📖 How to Use

### View All Commands
```bash
go run main.go
```

### Add a Task
```bash
go run main.go add "Buy groceries"
go run main.go add "Finish Go project"
```

### List All Tasks
```bash
go run main.go list
```

**Example Output:**
```
1. [PENDING] Buy groceries
2. [PENDING] Finish Go project
```

### Complete a Task
```bash
go run main.go complete 1
```

### Delete a Task
```bash
go run main.go delete 2
```

## 💾 Data Storage

Tasks are saved in `tasks.json` in the same directory as your program. The file is automatically created on first use.

**Example `tasks.json`:**
```json
[
  {
    "id": 1,
    "description": "Buy groceries",
    "completed": false
  },
  {
    "id": 2,
    "description": "Finish Go project",
    "completed": true
  }
]
```


## 🧠 AI Prompts Used in Development

### Prompt 1: Project Ideation
**Prompt:** *"I'm learning Go as a JavaScript developer. Suggest a simple CLI project that teaches structs, file I/O, JSON handling, and basic Go patterns. Should be completable in 2-3 hours."*

**AI Response Summary:**
- Suggested task manager CLI as perfect learning project
- Covers core Go concepts: structs, methods, file operations, JSON encoding/decoding
- Simple enough to build quickly but useful enough to be real
- No external dependencies needed (pure Go standard library)

**My Decision:** Perfect! Task managers are familiar, and I can compare this to how I'd build it in Node.js.

---

### Prompt 2: Structuring the Application
**Prompt:** *"Design the struct layout for a task manager in Go. Each task needs an ID, description, and completion status. Should I use pointers or values for the TaskManager?"*

**AI Response Summary:**
- Create a `Task` struct with ID (int), Description (string), Completed (bool)
- Add JSON tags for serialization: `json:"id"`
- Create a `TaskManager` struct to hold slice of tasks and filename
- Use pointer receiver for methods that modify state: `func (tm *TaskManager) AddTask()`
- This is similar to JavaScript classes, but more explicit about mutation

**Key Learning:** Pointer receivers (`*TaskManager`) modify the original, value receivers create copies. For task operations that change state, always use pointers.

---

### Prompt 3: File I/O and JSON Handling
**Prompt:** *"Show me how to read and write JSON files in Go. Compare it to Node.js fs.readFileSync and JSON.parse."*

**AI Response Summary:**
- Use `os.ReadFile(filename)` to read (returns bytes and error)
- Use `json.Unmarshal(data, &target)` to parse JSON into structs
- Use `json.MarshalIndent(data, "", "  ")` to convert structs to formatted JSON
- Use `os.WriteFile(filename, data, 0644)` to save
- Unlike Node.js where JSON.parse can throw exceptions, Go returns errors explicitly

**Code Pattern Learned:**
```go
data, err := os.ReadFile("file.json")
if err != nil {
    // Handle error
}
json.Unmarshal(data, &tm.Tasks)
```

**Key Difference from JS:** In Node.js I'd use try-catch. In Go, I check `if err != nil` after every operation.

---

### Prompt 4: Command-Line Arguments
**Prompt:** *"How do I parse command-line arguments in Go? I want to handle commands like 'add', 'list', 'complete <id>'. Compare to Node.js process.argv."*

**AI Response Summary:**
- Use `os.Args` slice (similar to `process.argv` in Node)
- `os.Args[0]` is the program name, `os.Args[1:]` are actual arguments
- For simple CLIs, use switch statements on first argument
- For complex CLIs, consider libraries like `cobra` or `flag` (but not needed here)
- Use `strconv.Atoi()` to convert string arguments to integers

**Code Pattern:**
```go
if len(os.Args) < 2 {
    // Show usage
}
command := os.Args[1]
switch command {
case "add":
    // handle add
}
```

---

### Prompt 5: Slice Manipulation (Deleting Items)
**Prompt:** *"In Go, how do I delete an item from a slice by index? In JavaScript I'd use array.splice() or filter()."*

**AI Response Summary:**
- Go doesn't have a built-in "delete from slice" function
- Use slice manipulation: `slice = append(slice[:i], slice[i+1:]...)`
- `slice[:i]` gets everything before index i
- `slice[i+1:]` gets everything after index i
- The `...` spreads the second slice (like JS spread operator)

**Key Learning:** This felt awkward at first compared to JS's array methods, but it's explicit about what's happening in memory.

---

### Prompt 6: Error Handling Best Practices
**Prompt:** *"My Go program can fail when reading files or parsing JSON. What's the idiomatic way to handle errors? Should I panic or return errors?"*

**AI Response Summary:**
- Use `panic` only for programmer errors (bugs), not expected failures
- For file not found, return gracefully (file might not exist on first run)
- For JSON parsing errors, inform the user
- Pattern: Check `if err != nil` immediately after operations that can fail
- Early returns keep code flat (avoid deep nesting)

**Before/After:**
```go
// Before (risky)
data, _ := os.ReadFile("file.json") // Ignoring error!

// After (safe)
data, err := os.ReadFile("file.json")
if err != nil {
    return // or handle gracefully
}
```

---

### Prompt 7: Making Output User-Friendly
**Prompt:** *"How can I make my CLI output more readable? Add colors, icons, or formatting in the terminal."*

**AI Response Summary:**
- For simple formatting, use Unicode emojis: ✓, ❌, 📋
- Use `fmt.Printf` with format strings for alignment
- For colors, use ANSI escape codes or libraries like `fatih/color`
- Keep it simple for learning - focus on clear text first

**My Choice:** Added Unicode icons and simple formatting. Keeps code simple while making output pleasant.

---

## 🎓 What I Learned Building This

### 1. Structs vs JavaScript Objects
- Go structs are typed and fixed at compile time
- JavaScript objects can have properties added dynamically
- Go's approach catches errors earlier but requires more upfront planning

### 2. Error Handling Philosophy
- JavaScript: "Try optimistically, catch exceptions"
- Go: "Check explicitly, handle errors immediately"
- Go's way is more verbose but makes error paths visible

### 3. Pointers Matter
- `func (tm TaskManager)` creates a copy - changes don't persist
- `func (tm *TaskManager)` modifies the original - changes persist
- In JavaScript, objects are always passed by reference (you don't choose)

### 4. The Power of Standard Library
- Built this entire app without installing any packages
- Go's standard library is comprehensive and well-designed
- In Node.js, I'd probably reach for `commander` or `yargs` for CLI parsing

### 5. Compilation Benefits
- Go catches type errors, undefined variables, unused imports at compile time
- JavaScript catches these only at runtime (or never)
- The extra step of compiling saves debugging time later

## 🐛 Common Issues & Solutions

### Issue 1: "undefined: json"
**Error Message:**
```
./main.go:5:2: undefined: json
```

**Solution:** Add import at the top:
```go
import (
    "encoding/json"
)
```

---

### Issue 2: "cannot use tm (type TaskManager) as type *TaskManager"
**Cause:** Trying to call a pointer receiver method on a value.

**Solution:** Either:
- Pass pointer when creating: `tm := &TaskManager{}`
- Or change method receiver from `*TaskManager` to `TaskManager`

---

### Issue 3: Tasks not persisting between runs
**Cause:** `saveTasks()` not being called after modifications.

**Solution:** Add `tm.saveTasks()` after every `AddTask`, `CompleteTask`, `DeleteTask`.

---

### Issue 4: "invalid argument: cannot convert 2 (untyped int constant) to string"
**Cause:** Trying to pass a number where a string is expected.

**Solution:** Use `strconv.Atoi()` to convert strings to integers:
```go
id, err := strconv.Atoi(os.Args[2])
```

---

## 🎯 Next Steps to Extend This Project

1. **Add Due Dates:** Extend Task struct with a `DueDate time.Time` field
2. **Add Priorities:** Add "High", "Medium", "Low" priority levels
3. **Search/Filter:** Add command to search tasks by keyword
4. **Statistics:** Show completion percentage and task counts
5. **Categories:** Group tasks by category/project
6. **Colors:** Add terminal colors using ANSI codes or `fatih/color` library
7. **Tests:** Write unit tests for each TaskManager method

## 📚 Resources That Helped

- **Go by Example - JSON:** https://gobyexample.com/json
- **Go by Example - Command-Line Arguments:** https://gobyexample.com/command-line-arguments
- **Go Standard Library - os package:** https://pkg.go.dev/os
- **Go Standard Library - encoding/json:** https://pkg.go.dev/encoding/json

## 🤝 Testing & Feedback

### Peer Testing Session 1 - [Date]
**Tester:** [Name]

**What worked:**
- Setup instructions were clear
- Program ran on first try
- Loved the emoji icons in output

**What didn't work:**
- Confused about where `tasks.json` file is created
- Wasn't sure if task IDs reset after deletion

**Changes made:**
- Added "Data Storage" section to README explaining `tasks.json`
- Added note that IDs are permanent (don't reuse deleted IDs)

---

### Peer Testing Session 2 - [Date]
**Tester:** [Name]

**What worked:**
- Code comments were helpful
- Liked comparing Go patterns to JavaScript

**What didn't work:**
- Got "command not found" error when trying `./taskmanager`
- Didn't know about `go build` step

**Changes made:**
- Clarified `go run` vs `go build` in setup instructions
- Added note about `.exe` extension on Windows

---

## ✅ Project Checklist

- [x] Working Go code with proper structure
- [x] All CRUD operations (Create, Read, Update, Delete)
- [x] Persistent storage with JSON
- [x] Error handling for edge cases
- [x] Clear README with setup instructions
- [x] Documented AI prompts used
- [x] Peer tested and iterated
- [x] Code comments explaining key concepts
- [x] Comparison to JavaScript where relevant

## 📝 License

This is a learning project - feel free to use, modify, and learn from it!

---
