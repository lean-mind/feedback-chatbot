// Package storage stores feedback reports and usage events as JSON Lines on a persistent volume.
package storage

import (
	"bufio"
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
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
	file, err := os.OpenFile(f.path, os.O_CREATE|os.O_APPEND|os.O_RDWR, 0o640)
	if err != nil {
		return err
	}
	// A crash can leave the last line without its newline; starting a new line keeps the new
	// record from being glued to (and lost with) the cut one.
	record := append(line, '\n')
	if endsMidLine(file) {
		record = append([]byte{'\n'}, record...)
	}
	if _, err := file.Write(record); err != nil {
		_ = file.Close()
		return err
	}
	return file.Close()
}

func endsMidLine(file *os.File) bool {
	info, err := file.Stat()
	if err != nil || info.Size() == 0 {
		return false
	}
	last := make([]byte, 1)
	if _, err := file.ReadAt(last, info.Size()-1); err != nil {
		return false
	}
	return last[0] != '\n'
}

// readAll calls visit for every readable value in write order. A line that cannot be read (cut
// by a crash, edited by hand, written by an older version) is skipped with a warning that names
// the file and line number, never its content: it holds student text. One bad line must not take
// down every report, the dashboard and the exports.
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

	reader := bufio.NewReader(file)
	for number := 1; ; number++ {
		line, readErr := reader.ReadBytes('\n')
		if number == 1 {
			line = bytes.TrimPrefix(line, []byte("\xef\xbb\xbf"))
		}
		if trimmed := bytes.TrimSpace(line); len(trimmed) > 0 {
			var value T
			if err := json.Unmarshal(trimmed, &value); err != nil {
				slog.Warn("skipping unreadable line", "file", filepath.Base(f.path), "line", number, "error", errorKind(err))
			} else {
				visit(value)
			}
		}
		if errors.Is(readErr, io.EOF) {
			return nil
		}
		if readErr != nil {
			return fmt.Errorf("read %s: %w", filepath.Base(f.path), readErr)
		}
	}
}

// errorKind names what is wrong without echoing the text of the line, which json errors can quote.
func errorKind(err error) string {
	var syntax *json.SyntaxError
	var typed *json.UnmarshalTypeError
	switch {
	case errors.As(err, &syntax):
		return "invalid JSON"
	case errors.As(err, &typed):
		return "unexpected type for field " + typed.Field
	default:
		return "unreadable"
	}
}

// CheckWritable proves at startup that the data folder exists (it is created if missing) and that
// files can be written in it. Without this, a read-only volume lets the server start and then
// answer 500 to every student, which nobody notices until the feedback is already lost.
func CheckWritable(dir string) error {
	if err := os.MkdirAll(dir, 0o750); err != nil {
		return fmt.Errorf("data folder %q cannot be created: %w", dir, err)
	}
	probe, err := os.CreateTemp(dir, ".write-check-*")
	if err != nil {
		return fmt.Errorf("data folder %q is not writable (is the volume mounted read-only or owned by another user?): %w", dir, err)
	}
	name := probe.Name()
	if _, err := probe.Write([]byte("ok")); err != nil {
		_ = probe.Close()
		_ = os.Remove(name)
		return fmt.Errorf("data folder %q is not writable: %w", dir, err)
	}
	if err := probe.Close(); err != nil {
		_ = os.Remove(name)
		return fmt.Errorf("data folder %q is not writable: %w", dir, err)
	}
	return os.Remove(name)
}
