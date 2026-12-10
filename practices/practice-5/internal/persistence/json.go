package persistence

import (
	"encoding/json/jsontext"
	"encoding/json/v2"
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"github.com/danzori/practices/practice-5/internal/tasks"
)

func Load(path string) (tasks.State, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return tasks.State{NextID: 1}, nil
		}

		return tasks.State{}, fmt.Errorf("failed to load %q: %w", path, err)
	}

	var state tasks.State
	if err := json.Unmarshal(data, &state, json.RejectUnknownMembers(true)); err != nil {
		return tasks.State{}, fmt.Errorf("decode %q: %w", path, err)
	}

	if err := state.Validate(); err != nil {
		return tasks.State{}, fmt.Errorf("validate %q: %w", path, err)
	}

	return state, nil
}

func Save(path string, state tasks.State) error {
	if err := state.Validate(); err != nil {
		return fmt.Errorf("validate state for %q: %w", path, err)
	}

	data, err := json.Marshal(state, jsontext.WithIndent("\t"))
	if err != nil {
		return fmt.Errorf("encode state for %q: %w", path, err)
	}

	tmp, err := os.CreateTemp(filepath.Dir(path), ".tasks-*.tmp")
	if err != nil {
		return err
	}

	defer os.Remove(tmp.Name())

	if _, err := tmp.Write(append(data, '\n')); err != nil {
		_ = tmp.Close()

		return err
	}

	if err := tmp.Sync(); err != nil {
		_ = tmp.Close()

		return err
	}

	if err := tmp.Close(); err != nil {
		return err
	}

	return os.Rename(tmp.Name(), path)
}
