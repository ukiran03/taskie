package main

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
	taskie "ukiran/taskie/internal"
)

var todoFileName = ".todo.json"
var commands = map[string]*Command{}
var ls = &taskie.List{}

type Command struct {
	Run   func(args []string)
	Usage string
}

func registerCommand(name string, cmd *Command) {
	commands[name] = cmd
}

func main() {
	if len(os.Args) < 2 {
		fmt.Println("Usage: todo <command> [args]")
		os.Exit(1)
	}
	if os.Getenv("TODO_FILENAME") != "" {
		todoFileName = os.Getenv("TODO_FILENAME")
	}

	// initial read to do items from file
	if err := ls.Get(todoFileName); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	cmdName := os.Args[1]
	cmd, ok := commands[cmdName]
	if !ok {
		fmt.Println("Unknown command:", cmdName)
		os.Exit(1)
	}
	cmd.Run(os.Args[2:])
}

func init() {
	registerCommand("mark", &Command{
		Usage: "taskie mark <done|todo|progress> <index>",
		Run:   func(args []string) { handleMark(ls, args) },
	})
	registerCommand("list", &Command{
		Usage: "taskie list <done|todo|progress>",
		Run:   func(args []string) { handleList(ls, args) },
	})
	registerCommand("add", &Command{
		Usage: "taskie add <task name>|STDIN",
		Run:   func(args []string) { handleAdd(ls, args) },
	})
	registerCommand("update", &Command{
		Usage: "taskie update <index> <new name>",
		Run:   func(args []string) { handleUpdate(ls, args) },
	})
	registerCommand("delete", &Command{
		Usage: "taskie delete <index>",
		Run:   func(args []string) { handleDelete(ls, args) },
	})
}

func handleMark(l *taskie.List, args []string) {
	if len(args) < 2 {
		graceExit(fmt.Errorf("Usage: %s", commands["mark"].Usage))
	}
	cmdArg := args[0]
	index, err := strconv.Atoi(args[1])
	if err != nil {
		graceExit(err)
	}
	switch cmdArg {
	case "done":
		l.MarkDone(index)
	case "progress":
		l.MarkProgress(index)
	case "todo":
		l.MarkTodo(index)
	}
	graceExit(l.Save(todoFileName))
}

func handleAdd(l *taskie.List, args []string) {
	tasks, err := getTasks(os.Stdin, args...)
	graceExit(err)
	for _, t := range tasks {
		l.Add(t)
		fmt.Println(t, "added successfully")
	}
	graceExit(l.Save(todoFileName))
}

func handleUpdate(l *taskie.List, args []string) {
	if len(args) < 2 {
		graceExit(fmt.Errorf("Usage: %s", commands["update"].Usage))
	}
	index, err := strconv.Atoi(args[0])
	if err != nil {
		graceExit(fmt.Errorf("Usage: %s", commands["update"].Usage))
	}
	taskName := args[1]

	err = l.Update(index, taskName)
	if err != nil {
		graceExit(err)
	}
	graceExit(l.Save(todoFileName))
}

func handleDelete(l *taskie.List, args []string) {
	if len(args) != 1 {
		graceExit(fmt.Errorf("Usage: %s", commands["delete"].Usage))
	}
	index, err := strconv.Atoi(args[0])
	graceExit(err)
	err = l.Delete(index)
	if err != nil {
		graceExit(err)
	}
	graceExit(l.Save(todoFileName))
}

func handleList(l *taskie.List, args []string) {
	var tl taskie.List
	if len(args) < 1 {
		tl = l.ListTasks(-1)
	} else {
		st := args[0] // ignore rest args
		switch st {
		case "done":
			tl = l.ListTasks(taskie.StatusDone)
		case "progress":
			tl = l.ListTasks(taskie.StatusInProgress)
		case "todo":
			tl = l.ListTasks(taskie.StatusTodo)
		default:
			graceExit(fmt.Errorf("Unknown status: %s\n%v", st, commands["list"].Usage))
		}
	}
	fmt.Println(&tl)
}

func graceExit(err error) {
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func getTasks(r io.Reader, args ...string) ([]string, error) {
	var tasks []string
	// via ARGs
	if len(args) > 0 {
		task := strings.Join(args, " ")
		tasks = append(tasks, task)
		return tasks, nil
	}
	// via STDIN
	s := bufio.NewScanner(r)
	for s.Scan() {
		if len(s.Text()) == 0 {
			return nil, fmt.Errorf("Task cannot be blank")
		}
		tasks = append(tasks, s.Text())
	}
	if err := s.Err(); err != nil {
		return nil, err
	}
	return tasks, nil
}
