// Package storage stores feedback reports and usage events as JSON Lines on a persistent volume.
package storage

import (
	"bufio"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sync"
)

// jsonlFile is an append-only file of JSON values, one per line, safe for one server instance.
type jsonlFile[T any] struct {
	path string
	mu   sync.Mutex
}

func newJSONLFile[T any](path string) (*jsonlFile[T], error) {
	if err := os.MkdirAll(filepath.Dir(path), 0o750); err != nil {
		return nil, fmt.Errorf("create data directory: %w", err)
	}
	return &jsonlFile[T]{path: path}, nil
}

func (f *jsonlFile[T]) append(value T) error {
	line, err := json.Marshal(value)
	if err != nil {
		return err
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	file, err := os.OpenFile(f.path, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o640)
	if err != nil {
		return err
	}
	if _, err := file.Write(append(line, '\n')); err != nil {
		_ = file.Close()
		return err
	}
	return file.Close()
}

// readAll calls visit for every stored value in write order.
func (f *jsonlFile[T]) readAll(visit func(T)) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	file, err := os.Open(f.path)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	scanner.Buffer(make([]byte, 0, 64*1024), 1024*1024)
	for scanner.Scan() {
		var value T
		if err := json.Unmarshal(scanner.Bytes(), &value); err != nil {
			return fmt.Errorf("read %s: %w", filepath.Base(f.path), err)
		}
		visit(value)
	}
	return scanner.Err()
}
