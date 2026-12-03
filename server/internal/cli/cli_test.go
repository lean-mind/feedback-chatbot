package cli

import (
	"bufio"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func choose(t *testing.T, input string, options ...string) (int, string, error) {
	t.Helper()
	var out strings.Builder
	index, err := Choose(bufio.NewReader(strings.NewReader(input)), &out, "Where to?", options)
	return index, out.String(), err
}

func TestChooseReturnsTheZeroBasedIndexOfTheNumberTyped(t *testing.T) {
	index, shown, err := choose(t, "2\n", "CSV files", "JSON Lines", "Notion")
	if err != nil || index != 1 {
		t.Fatalf("index = %d, err = %v", index, err)
	}
	for _, want := range []string{"Where to?", "1) CSV files", "2) JSON Lines", "3) Notion"} {
		if !strings.Contains(shown, want) {
			t.Errorf("the question must show %q:\n%s", want, shown)
		}
	}
}

func TestChooseAsksAgainOnAnythingThatIsNotAListedNumber(t *testing.T) {
	index, shown, err := choose(t, "x\n0\n4\n\n 3 \n", "a", "b", "c")
	if err != nil || index != 2 {
		t.Fatalf("index = %d, err = %v", index, err)
	}
	if strings.Count(shown, "not valid") != 4 {
		t.Errorf("each wrong answer must be said, got:\n%s", shown)
	}
}

func TestChooseFailsWhenTheInputEndsInsteadOfLooping(t *testing.T) {
	if _, _, err := choose(t, "x\n", "a", "b"); err == nil {
		t.Fatal("an input that ends before a valid answer must be an error")
	}
}

func TestChooseAcceptsTheLastAnswerWithoutANewline(t *testing.T) {
	if index, _, err := choose(t, "2", "a", "b"); err != nil || index != 1 {
		t.Fatalf("index = %d, err = %v", index, err)
	}
}

func TestIsTerminalIsFalseForEverythingThatIsNotAPerson(t *testing.T) {
	devNull, err := os.Open(os.DevNull)
	if err != nil {
		t.Fatal(err)
	}
	defer devNull.Close()
	if IsTerminal(devNull) {
		t.Error("/dev/null is a character device but nobody is typing: scripts and CI use it as input")
	}
	file, err := os.Create(filepath.Join(t.TempDir(), "input"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	if IsTerminal(file) {
		t.Error("a regular file is not a terminal")
	}
	reader, writer, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	defer reader.Close()
	defer writer.Close()
	if IsTerminal(reader) {
		t.Error("a pipe is not a terminal")
	}
	if IsTerminal(nil) {
		t.Error("no file is not a terminal")
	}
}
