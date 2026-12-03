// Package csvfile keeps reports and usage events in CSV files a person can open in a spreadsheet.
// The reports file has one readable row per conversation and a `data` column with the whole report
// as JSON: reading trusts that column, the other cells are only for people.
package csvfile

import (
	"bytes"
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"slices"
	"sync"
	"time"
)

// table is one CSV file with a header row, safe for one server instance.
type table struct {
	path    string
	columns []string // the header written into a new file
	mu      sync.Mutex
}

func newTable(path string, columns []string) (*table, error) {
	if err := os.MkdirAll(filepath.Dir(path), 0o750); err != nil {
		return nil, fmt.Errorf("create data directory: %w", err)
	}
	return &table{path: path, columns: columns}, nil
}

type contents struct {
	header  []string
	records [][]string
	lines   []int // the line each record starts at, for warnings
	damaged bool  // some line could not be parsed as CSV
}

func (c contents) column(name string) int { return slices.Index(c.header, name) }

// read parses the file. A line that is not valid CSV is skipped with a warning that names the
// file and the line, never its content: it holds student text. A missing file is empty.
func (t *table) read() (contents, error) {
	raw, err := os.ReadFile(t.path)
	if errors.Is(err, os.ErrNotExist) {
		return contents{}, nil
	}
	if err != nil {
		return contents{}, err
	}
	reader := csv.NewReader(bytes.NewReader(bytes.TrimPrefix(raw, []byte("\xef\xbb\xbf"))))
	reader.FieldsPerRecord = -1
	var found contents
	for {
		record, err := reader.Read()
		if errors.Is(err, io.EOF) {
			return found, nil
		}
		var parseErr *csv.ParseError
		if errors.As(err, &parseErr) {
			found.damaged = true
			slog.Warn("skipping unreadable CSV line", "file", filepath.Base(t.path), "line", parseErr.StartLine)
			continue
		}
		if err != nil {
			return contents{}, fmt.Errorf("read %s: %w", filepath.Base(t.path), err)
		}
		line, _ := reader.FieldPos(0)
		if found.header == nil {
			found.header = record
			continue
		}
		found.records = append(found.records, record)
		found.lines = append(found.lines, line)
	}
}

// append adds one record at the end, writing the header first when the file is new or empty.
func (t *table) append(header []string, record []string) error {
	file, err := os.OpenFile(t.path, os.O_CREATE|os.O_APPEND|os.O_RDWR, 0o640)
	if err != nil {
		return err
	}
	var out bytes.Buffer
	writer := csv.NewWriter(&out)
	info, err := file.Stat()
	if err != nil {
		_ = file.Close()
		return err
	}
	switch {
	case info.Size() == 0:
		_ = writer.Write(header)
	case endsMidLine(file, info.Size()):
		// A crash can leave the last line without its newline; start a new one so the new row is
		// not glued to the cut one.
		out.WriteByte('\n')
	}
	_ = writer.Write(record)
	writer.Flush()
	if _, err := file.Write(out.Bytes()); err != nil {
		_ = file.Close()
		return err
	}
	return file.Close()
}

func endsMidLine(file *os.File, size int64) bool {
	last := make([]byte, 1)
	if _, err := file.ReadAt(last, size-1); err != nil {
		return false
	}
	return last[0] != '\n'
}

// rewrite replaces the whole file atomically: a crash leaves either the old file or the new one.
func (t *table) rewrite(header []string, records [][]string) error {
	temp, err := os.CreateTemp(filepath.Dir(t.path), ".rewrite-*")
	if err != nil {
		return err
	}
	name := temp.Name()
	writer := csv.NewWriter(temp)
	_ = writer.Write(header)
	for _, record := range records {
		_ = writer.Write(record)
	}
	writer.Flush()
	failure := writer.Error()
	if failure == nil {
		failure = temp.Chmod(0o640)
	}
	if err := temp.Close(); failure == nil {
		failure = err
	}
	if failure != nil {
		_ = os.Remove(name)
		return failure
	}
	return os.Rename(name, t.path)
}

// quarantine is for a file with a line that is not valid CSV, typically a write cut by a crash
// that left a quote open. Left alone, that quote would swallow every row appended after it. The
// file is copied untouched next to itself (so nothing is lost) and rewritten with what could be
// read.
func (t *table) quarantine(found contents) error {
	raw, err := os.ReadFile(t.path)
	if err != nil {
		return err
	}
	backup := t.path + ".damaged-" + time.Now().UTC().Format("20060102T150405")
	if err := os.WriteFile(backup, raw, 0o640); err != nil {
		return fmt.Errorf("keep a copy of the damaged file: %w", err)
	}
	slog.Warn("damaged CSV file: kept a copy and rewrote it with the readable rows",
		"file", filepath.Base(t.path), "copy", filepath.Base(backup))
	return t.rewrite(found.header, found.records)
}
