package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"strconv"
	"time"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

var (
	errUsage      = errors.New("некорректные аргументы команды")
	errMissingDSN = errors.New("задайте TASKS_DSN")
)

const usage = `
	Команды:
	  projects
	  list
	  get <task_id>
	  by-project <project_id>
	  create <project_id> <title> <priority>
	  complete <task_id>
	  delete <task_id>
`

func main() {
	err := runApp(os.Args[1:])
	if err == nil {
		return
	}

	switch {
	case errors.Is(err, errUsage):
		fmt.Fprint(os.Stderr, usage)
		os.Exit(2)

	case errors.Is(err, errMissingDSN):
		fmt.Fprintln(os.Stderr, err)
		os.Exit(2)

	default:
		fmt.Fprintln(os.Stderr, "ошибка:", err)
		os.Exit(1)
	}
}

func runApp(args []string) error {
	if len(args) == 0 {
		return errUsage
	}

	dsn := os.Getenv("TASKS_DSN")
	if dsn == "" {
		return errMissingDSN
	}

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{DisableAutomaticPing: true})
	if err != nil {
		return fmt.Errorf("инициализация gorm: %w", err)
	}

	pool, err := db.DB()
	if err != nil {
		return fmt.Errorf("получение пула соединений: %w", err)
	}

	defer pool.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
	defer cancel()

	if err = pool.PingContext(ctx); err != nil {
		return fmt.Errorf("подключение к postgres: %w", err)
	}

	return run(ctx, db, args)
}

func run(ctx context.Context, db *gorm.DB, args []string) error {
	if len(args) == 0 {
		return errUsage
	}

	switch args[0] {
	case "projects":
		if len(args) != 1 {
			return errUsage
		}

		projects, err := listProjects(ctx, db)
		if err != nil {
			return err
		}

		for _, project := range projects {
			fmt.Printf("%d | %s\n", project.ID, project.Name)
		}

	case "list":
		if len(args) != 1 {
			return errUsage
		}

		tasks, err := listTasks(ctx, db)
		if err != nil {
			return err
		}

		for _, task := range tasks {
			printTask(task)
		}

	case "get", "by-project", "complete", "delete":
		return runIDCommand(ctx, db, args)

	case "create":
		return runCreate(ctx, db, args)

	default:
		return errUsage
	}

	return nil
}

func runIDCommand(ctx context.Context, db *gorm.DB, args []string) error {
	if len(args) != 2 {
		return errUsage
	}

	id, err := parseID(args[1])
	if err != nil {
		return err
	}

	switch args[0] {
	case "get":
		item, err := getTask(ctx, db, id)
		if err != nil {
			return err
		}

		printTask(item)

	case "by-project":
		tasks, err := listProjectTasks(ctx, db, id)
		if err != nil {
			return err
		}

		for _, task := range tasks {
			printTask(task)
		}

	case "complete":
		if err := completeTask(ctx, db, id); err != nil {
			return err
		}

		fmt.Printf("задача %d завершена\n", id)

	case "delete":
		if err := deleteTask(ctx, db, id); err != nil {
			return err
		}

		fmt.Printf("задача %d удалена\n", id)

	default:
		return errUsage
	}

	return nil
}

func runCreate(ctx context.Context, db *gorm.DB, args []string) error {
	if len(args) != 4 {
		return errUsage
	}

	projectID, err := parseID(args[1])
	if err != nil {
		return err
	}

	priority, err := strconv.ParseInt(args[3], 10, 16)
	if err != nil {
		return fmt.Errorf("приоритет должен быть целым числом 1..3: %w", err)
	}

	item, err := createTask(ctx, db, projectID, args[2], int16(priority))
	if err != nil {
		return err
	}

	printTask(item)

	return nil
}

func parseID(raw string) (int64, error) {
	id, err := strconv.ParseInt(raw, 10, 64)
	if err != nil || id <= 0 {
		return 0, fmt.Errorf("ожидается положительный ID, получено %q", raw)
	}

	return id, nil
}

func printTask(task Task) {
	fmt.Printf(
		"%d | проект %d (%s) | %s | статус=%s | приоритет=%d\n",
		task.ID, task.ProjectID, task.Project.Name, task.Title, task.Status, task.Priority,
	)
}
