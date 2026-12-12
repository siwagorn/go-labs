package storage

import (
	"encoding/json"
	"errors"
	"os"
	"sync"
)

const todoFile = "todo.json"

type Task struct {
	ID     int    `json:"id"`
	Title  string `json:"title"`
	Source string `json:"source"`
}

var mu sync.Mutex

// AppendTask reads existing tasks from todo.json (if any), appends a new task, and writes it back.
func AppendTask(title, source string) (Task, error) {
	mu.Lock()
	defer mu.Unlock()

	var tasks []Task
	data, err := os.ReadFile(todoFile)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return Task{}, err
	}
	if len(data) > 0 {
		if err := json.Unmarshal(data, &tasks); err != nil {
			return Task{}, err
		}
	}

	task := Task{
		ID:     len(tasks) + 1,
		Title:  title,
		Source: source,
	}
	tasks = append(tasks, task)

	out, err := json.MarshalIndent(tasks, "", "  ")
	if err != nil {
		return Task{}, err
	}
	if err := os.WriteFile(todoFile, out, 0o644); err != nil {
		return Task{}, err
	}

	return task, nil
}
