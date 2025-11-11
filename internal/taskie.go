package taskie

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"time"
)

type Status int

const (
	StatusTodo Status = iota
	StatusInProgress
	StatusDone
)

type Task struct {
	// Id int // Id should not be unique, it should be keep changing
	// as we modify task list
	Title     string    `json:"title"`
	Status    Status    `json:"status"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type List []Task

func (l *List) Add(task string) {
	t := Task{
		Title:     task,
		Status:    StatusTodo,
		CreatedAt: time.Now(),
		UpdatedAt: time.Time{},
	}
	*l = append(*l, t)
}

func (l *List) Update(i int, task string) error {
	ls := *l
	err := l.CheckExist(i)
	if err != nil {
		return err
	}
	ls[i-1].Title = task
	ls[i-1].UpdatedAt = time.Now()
	return nil
}

func (l *List) Delete(i int) error {
	ls := *l
	err := l.CheckExist(i)
	if err != nil {
		return err
	}
	*l = append(ls[:i-1], ls[i:]...)
	return nil
}

func (l *List) MarkDone(i int) error {
	ls := *l
	err := l.CheckExist(i)
	if err != nil {
		return err
	}
	ls[i-1].Status = StatusDone
	ls[i-1].UpdatedAt = time.Now()
	return nil
}

func (l *List) MarkTodo(i int) error {
	ls := *l
	err := l.CheckExist(i)
	if err != nil {
		return err
	}
	ls[i-1].Status = StatusTodo
	ls[i-1].UpdatedAt = time.Now()
	return nil
}

func (l *List) MarkProgress(i int) error {
	ls := *l
	err := l.CheckExist(i)
	if err != nil {
		return err
	}
	ls[i-1].Status = StatusInProgress
	ls[i-1].UpdatedAt = time.Now()
	return nil
}

func (l *List) CheckExist(i int) error {
	if i <= 0 || i > len(*l) {
		return fmt.Errorf("Task %d does not exist", i)
	}
	return nil
}

func (l *List) Save(filename string) error {
	data, err := json.Marshal(l)
	if err != nil {
		return err
	}
	return os.WriteFile(filename, data, 0644)
}

func (l *List) Get(filename string) error {
	data, err := os.ReadFile(filename)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil
		}
		return err
	}
	if len(data) == 0 {
		return nil
	}
	return json.Unmarshal(data, l)
}

func (l *List) String() string {
	var formated string
	for i, t := range *l {
		formated += t.FormatTask(i, true, false)
	}
	return formated
}

func (l *List) ListTasks(status Status) []Task {
	if status < 0 || status > 3 {
		return *l
	}
	var taskList []Task
	// Iterating over the list of tasks
	for _, t := range *l {
		if t.Status == status {
			taskList = append(taskList, t) // Append pointer to the task
		}
	}
	return taskList
}

func (t *Task) FormatTask(index int, status, verbose bool) string {
	var timeInfo, statusInfo string
	if verbose {
		timeInfo = " (" + t.CreatedAt.Format(time.ANSIC) + ")"
	}
	if status {
		switch t.Status {
		case StatusDone:
			statusInfo = "X"
		case StatusInProgress:
			statusInfo = "-"
		case StatusTodo:
			statusInfo = " "
		}
	}
	return fmt.Sprintf("%s %d: %s%v\n", statusInfo, index+1, t.Title, timeInfo)
}
