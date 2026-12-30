// Package store reads and writes the JSON data file.
package store

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"github.com/Asm-Rumman/go-grant-tracker/internal/model"
)

// Load reads the data file. A missing file is not an error: it simply means
// nothing has been recorded yet, so an empty data set is returned.
func Load(path string) (*model.Data, error) {
	raw, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return &model.Data{NextExpenseID: 1}, nil
	}
	if err != nil {
		return nil, fmt.Errorf("read %s: %w", path, err)
	}
	var d model.Data
	if err := json.Unmarshal(raw, &d); err != nil {
		return nil, fmt.Errorf("parse %s: %w", path, err)
	}
	if d.NextExpenseID < 1 {
		d.NextExpenseID = 1
		for _, e := range d.Expenses {
			if e.ID >= d.NextExpenseID {
				d.NextExpenseID = e.ID + 1
			}
		}
	}
	return &d, nil
}

// Save writes the data file atomically: it writes a temporary file in the
// same folder and renames it, so a crash never leaves a half-written file.
func Save(path string, d *model.Data) error {
	raw, err := json.MarshalIndent(d, "", "  ")
	if err != nil {
		return fmt.Errorf("encode data: %w", err)
	}
	raw = append(raw, '\n')
	tmp, err := os.CreateTemp(filepath.Dir(path), ".granttracker-*.tmp")
	if err != nil {
		return fmt.Errorf("create temp file: %w", err)
	}
	tmpName := tmp.Name()
	if _, err := tmp.Write(raw); err != nil {
		tmp.Close()
		os.Remove(tmpName)
		return fmt.Errorf("write temp file: %w", err)
	}
	if err := tmp.Close(); err != nil {
		os.Remove(tmpName)
		return fmt.Errorf("close temp file: %w", err)
	}
	if err := os.Rename(tmpName, path); err != nil {
		os.Remove(tmpName)
		return fmt.Errorf("replace %s: %w", path, err)
	}
	return nil
}
