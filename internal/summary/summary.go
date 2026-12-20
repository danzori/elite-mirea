package summary

import "sync"

type Task struct {
	ID     int
	Status string
}

type Counts struct {
	New   int
	Done  int
	Other int
}

func Count(tasks []Task, workers int) Counts {
	if len(tasks) == 0 {
		return Counts{}
	}

	workers = min(max(workers, 1), len(tasks))

	jobs := make(chan Task)
	results := make(chan string)

	var wg sync.WaitGroup

	for range workers {
		wg.Go(
			func() {
				for task := range jobs {
					results <- task.Status
				}
			},
		)
	}

	go func() {
		for _, task := range tasks {
			jobs <- task
		}

		close(jobs)
	}()

	go func() {
		wg.Wait()
		close(results)
	}()

	var counts Counts

	for status := range results {
		switch status {
		case "new":
			counts.New++
		case "done":
			counts.Done++
		default:
			counts.Other++
		}
	}

	return counts
}
