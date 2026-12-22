package persistence

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"example.com/go-practice-01/internal/tasks"
)

// TODO: if path is absent, return an empty state with NextID=1.
// If the file exists, decode exactly one JSON document, validate it via Restore,
// and return a meaningful error for corrupted data. Do NOT silently reset it.
func Load(path string) (tasks.State, error) {
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return tasks.State{NextID: 1}, nil
	}
	if err != nil {
		return tasks.State{}, fmt.Errorf("прочитать %q: %w", path, err)
	}
	var state tasks.State

	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.DisallowUnknownFields()

	err = decoder.Decode(&state)

	if err != nil {
		return tasks.State{}, fmt.Errorf("декодировать JSON из %q: %w", path, err)
	}

	var last any
	err = decoder.Decode(&last)
	if err == nil {
		return tasks.State{}, fmt.Errorf("в %q больше одного JSON-значения", path)
	}
	if err != io.EOF {
		return tasks.State{}, fmt.Errorf("лишние данные после JSON в %q: %w", path, err)
	}
	err = tasks.NewMemoryStore().Restore(state)
	if err != nil {
		return tasks.State{}, fmt.Errorf("некорректные данные в %q: %w", path, err)
	}
	return state, nil

}

func Save(path string, state tasks.State) error {
	err := tasks.NewMemoryStore().Restore(state)
	if err != nil {
		return fmt.Errorf("некорректные данные для %q: %w", path, err)
	}

	data, err := json.MarshalIndent(state, "", "  ")
	if err != nil {
		return fmt.Errorf("подготовить JSON для %q: %w", path, err)
	}
	data = append(data, '\n')

	file, err := os.CreateTemp(filepath.Dir(path), ".tasks-*.tmp")
	if err != nil {
		return fmt.Errorf("создать временный файл для %q: %w", path, err)
	}
	defer os.Remove(file.Name())
	defer file.Close()

	if _, err := file.Write(data); err != nil {
		return fmt.Errorf("записать JSON для %q: %w", path, err)
	}
	if err := file.Sync(); err != nil {
		return fmt.Errorf("синхронизировать временный файл для %q: %w", path, err)
	}
	if err := file.Close(); err != nil {
		return fmt.Errorf("закрыть временный файл для %q: %w", path, err)
	}
	if err := os.Rename(file.Name(), path); err != nil {
		return fmt.Errorf("заменить %q: %w", path, err)
	}
	return nil
}
