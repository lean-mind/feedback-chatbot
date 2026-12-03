// Package cli has the small pieces the command line tools share, standard library only.
package cli

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"runtime"
	"strconv"
	"strings"
)

// Choose shows a numbered list and returns the zero-based index of the option typed. It asks again
// on an answer that is not a listed number, and fails when the input ends, so a closed pipe can
// never loop forever.
func Choose(in *bufio.Reader, out io.Writer, question string, options []string) (int, error) {
	fmt.Fprintln(out, "\n"+question)
	for i, option := range options {
		fmt.Fprintf(out, "  %d) %s\n", i+1, option)
	}
	for {
		fmt.Fprintf(out, "Choose 1-%d: ", len(options))
		line, err := in.ReadString('\n')
		answer := strings.TrimSpace(line)
		if err != nil && (!errors.Is(err, io.EOF) || answer == "") {
			return 0, errors.New("the input ended before the question was answered")
		}
		if number, convErr := strconv.Atoi(answer); convErr == nil && number >= 1 && number <= len(options) {
			return number - 1, nil
		}
		fmt.Fprintln(out, "That answer is not valid, try again.")
	}
}

// IsTerminal says whether a person may be typing at (or reading from) the file. A character device
// is not enough: /dev/null is one, and scripts and CI use it as input, so it is ruled out. Standard
// library only: the file must be a character device that is not the null device.
func IsTerminal(file *os.File) bool {
	if file == nil {
		return false
	}
	info, err := file.Stat()
	if err != nil || info.Mode()&os.ModeCharDevice == 0 {
		return false
	}
	if null, err := os.Stat(os.DevNull); err == nil && os.SameFile(info, null) {
		return false
	}
	return true
}

// Open asks the system to open a file or address with its default program (a page in the browser),
// without waiting for it.
func Open(path string) error {
	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "darwin":
		cmd = exec.Command("open", path)
	case "windows":
		cmd = exec.Command("rundll32", "url.dll,FileProtocolHandler", path)
	default:
		cmd = exec.Command("xdg-open", path)
	}
	return cmd.Start()
}
