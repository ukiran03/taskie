package taskie_test

import (
	"os"
	"testing"
	taskie "ukiran/taskie/internal"
)

func TestAdd(t *testing.T) {
	l := taskie.List{}
	taskName := "New Task"
	l.Add(taskName)
	if l[0].Title != taskName {
		t.Errorf("Expected %q, got %q instead.", taskName, l[0].Title)
	}
}

func TestMarkDone(t *testing.T) {
	l := taskie.List{}
	taskName := "New Task"
	l.Add(taskName)
	if l[0].Title != taskName {
		t.Errorf("Expected %q, got %q instead.", taskName, l[0].Title)
	}
	if l[0].Status == taskie.StatusDone {
		t.Errorf("New task should not be Done")
	}
	l.MarkDone(1)
	if l[0].Status != taskie.StatusDone {
		t.Errorf("New task should be Done")
	}
}

func TestMarkProgress(t *testing.T) {
	l := taskie.List{}
	taskName := "New Task"
	l.Add(taskName)
	if l[0].Title != taskName {
		t.Errorf("Expected %q, got %q instead.", taskName, l[0].Title)
	}
	if l[0].Status == taskie.StatusInProgress {
		t.Errorf("New task should not be InProgress")
	}
	l.MarkProgress(1)
	if l[0].Status != taskie.StatusInProgress {
		t.Errorf("New task should be Progress")
	}
}

func TestMarkTodo(t *testing.T) {
	l := taskie.List{}
	taskName := "New Task"
	l.Add(taskName)
	if l[0].Title != taskName {
		t.Errorf("Expected %q, got %q instead.", taskName, l[0].Title)
	}
	l.MarkDone(1)
	if l[0].Status != taskie.StatusDone {
		t.Errorf("New task should be Done")
	}
	l.MarkTodo(1)
	if l[0].Status != taskie.StatusTodo {
		t.Errorf("New task should be Todo")
	}
}

func TestDelete(t *testing.T) {
	l := taskie.List{}
	tasks := []string{
		"New task 1",
		"New task 2",
		"New task 3",
	}
	for _, v := range tasks {
		l.Add(v)
	}
	if l[0].Title != tasks[0] {
		t.Errorf("Expected %q, got %q instead", tasks[0], l[0].Title)
	}

	l.Delete(2)
	if len(l) != 2 {
		t.Errorf("Expected list lenthg %d, got %d instead", 2, len(l))
	}
	if l[1].Title != tasks[2] {
		t.Errorf("Expected %q, got %q instead.", tasks[2], l[1].Title)
	}
}

// ListTasks
func TestTaskFilterByStatus(t *testing.T) {
	l := taskie.List{}
	tasks := []string{
		"New task 1",
		"New task 2",
		"New task 3",
		"New task 4",
	}
	for _, v := range tasks {
		l.Add(v)
	}
	l.MarkDone(1)
	l.MarkProgress(2)

	var resultTasks taskie.List
	resultTasks = l.ListTasks(taskie.StatusDone)
	result := resultTasks.String()

	expected := "X 1: New task 1\n"
	if expected != result {
		t.Errorf("Expected %q,\ngot %q", expected, result)
	}
}

func TestSaveGet(t *testing.T) {
	l1 := taskie.List{}
	l2 := taskie.List{}
	taskName := "New Task"

	l1.Add(taskName)
	if l1[0].Title != taskName {
		t.Errorf("Expected %q, got %q instead.", taskName, l1[0].Title)
	}

	file, err := os.CreateTemp("", "")
	if err != nil {
		t.Fatalf("Error creating temp file: %s", err)
	}
	defer os.Remove(file.Name())

	if err := l1.Save(file.Name()); err != nil {
		t.Fatalf("Error saving list to file: %s", err)
	}
	if err := l2.Get(file.Name()); err != nil {
		t.Fatalf("Error getting list from file: %s", err)
	}
	if l1[0].Title != l2[0].Title {
		t.Errorf("Task %q should match %q task", l1[0].Title, l2[0].Title)
	}
}

//
