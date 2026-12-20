package summary

import "testing"

func TestCount(t *testing.T) {
	input := []Task{
		{ID: 1, Status: "new"},
		{ID: 2, Status: "done"},
		{ID: 3, Status: "new"},
		{ID: 4, Status: "unknown"},
	}
	want := Counts{
		New:   2,
		Done:  1,
		Other: 1,
	}

	for _, workers := range []int{-1, 0, 1, 2, 12} {
		if got := Count(input, workers); got != want {
			t.Errorf("workers=%d: got %+v; want %+v", workers, got, want)
		}
	}

	if got := Count(nil, 3); got != (Counts{}) {
		t.Errorf("empty input: %+v", got)
	}
}

func TestCount100Tasks(t *testing.T) {
	const taskCount = 100

	statuses := []string{"new", "done", "unknown"}
	tasks := make([]Task, 0, taskCount)

	for i := range taskCount {
		tasks = append(
			tasks, Task{
				ID:     i + 1,
				Status: statuses[i%len(statuses)],
			},
		)
	}

	var want Counts

	for _, task := range tasks {
		switch task.Status {
		case "new":
			want.New++
		case "done":
			want.Done++
		default:
			want.Other++
		}
	}

	for _, workers := range []int{1, 8} {
		if got := Count(tasks, workers); got != want {
			t.Errorf("workers=%d: got %+v, want %+v", workers, got, want)
		}
	}
}
