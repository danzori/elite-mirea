package main

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"

	"github.com/danzori/practices/practice-5/internal/persistence"
	"github.com/danzori/practices/practice-5/internal/tasks"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "Ошибка приложения:", err)
		os.Exit(1)
	}
}

func run() error {
	path := os.Getenv("TASKS_FILE")
	if path == "" {
		path = "tasks.json"
	}

	return runCLI(path)
}

func runCLI(path string) error {
	state, err := persistence.Load(path)
	if err != nil {
		return err
	}

	store := tasks.NewMemoryStore()
	if err := store.Restore(state); err != nil {
		return err
	}

	fmt.Println("Файл данных:", path)
	defer fmt.Println("Приложение завершено")

	err = runMenu(bufio.NewScanner(os.Stdin), store, path)
	if errors.Is(err, io.EOF) {
		return nil
	}

	return err
}

func runMenu(scanner *bufio.Scanner, store *tasks.MemoryStore, path string) error {
	for {
		fmt.Println("\n1 — добавить; 2 — список; 3 — завершить; 4 — удалить; 0 — выход")

		command, err := ask(scanner, "Команда: ")
		if err != nil {
			return err
		}

		switch command {
		case "0":
			return nil

		case "1":
			if err := addTask(scanner, store, path); err != nil {
				return err
			}

		case "2":
			list := store.List()
			if len(list) == 0 {
				fmt.Println("Список пуст")
			}

			for _, t := range list {
				fmt.Printf("#%d | %s | %s | приоритет %d\n", t.ID, t.Title, t.Status, t.Priority)
			}

		case "3", "4":
			if err := changeTask(scanner, store, path, command); err != nil {
				return err
			}

		default:
			fmt.Println("Неизвестная команда")
		}
	}
}

func addTask(scanner *bufio.Scanner, store *tasks.MemoryStore, path string) error {
	title, err := ask(scanner, "Название: ")
	if err != nil {
		return err
	}

	raw, err := ask(scanner, "Приоритет (1–3): ")
	if err != nil {
		return err
	}

	priority, err := strconv.Atoi(raw)
	if err != nil {
		fmt.Println("Приоритет должен быть целым числом")

		return nil //nolint:nilerr // Invalid input was reported; keep the menu running.
	}

	task, err := store.Add(title, priority)
	if err != nil {
		report(err)

		return nil
	}

	if err := persistence.Save(path, store.Snapshot()); err != nil {
		return fmt.Errorf("сохранение после добавления: %w", err)
	}

	fmt.Println("Добавлена задача ID:", task.ID)

	return nil
}

func changeTask(scanner *bufio.Scanner, store *tasks.MemoryStore, path, command string) error {
	raw, err := ask(scanner, "ID: ")
	if err != nil {
		return err
	}

	id, err := strconv.Atoi(raw)
	if err != nil {
		fmt.Println("ID должен быть целым числом")

		return nil //nolint:nilerr // Invalid input was reported; keep the menu running.
	}

	if command == "3" {
		err = store.Complete(id)
	} else {
		err = store.Delete(id)
	}

	if err != nil {
		report(err)

		return nil
	}

	if err := persistence.Save(path, store.Snapshot()); err != nil {
		return fmt.Errorf("сохранение после изменения: %w", err)
	}

	fmt.Println("Изменение сохранено")

	return nil
}

func ask(scanner *bufio.Scanner, prompt string) (string, error) {
	fmt.Print(prompt)

	if !scanner.Scan() {
		if err := scanner.Err(); err != nil {
			return "", err
		}

		return "", io.EOF
	}

	return strings.TrimSpace(scanner.Text()), nil
}

func report(err error) {
	switch {
	case errors.Is(err, tasks.ErrNotFound):
		fmt.Println("Задача не найдена")

	case errors.Is(err, tasks.ErrInvalid):
		fmt.Println("Некорректные данные задачи")

	case err != nil:
		fmt.Println("Ошибка:", err)

	default:
		return
	}
}
