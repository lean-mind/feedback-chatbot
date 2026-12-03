// Package devenv holds the pieces of the development command that have logic: reading a .env
// file, picking free ports, and building the environment of the server. It is plain standard
// library so the same command works on macOS, Linux and Windows.
package devenv

import (
	"bufio"
	"errors"
	"flag"
	"fmt"
	"io"
	"net"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

// ParseDotEnv reads KEY=VALUE lines. It ignores blank lines, comments and malformed lines, accepts
// an optional `export` prefix, and removes one pair of matching quotes around the value.
func ParseDotEnv(r io.Reader) map[string]string {
	values := map[string]string{}
	scanner := bufio.NewScanner(r)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		line = strings.TrimSpace(strings.TrimPrefix(line, "export "))
		key, value, found := strings.Cut(line, "=")
		key = strings.TrimSpace(key)
		if !found || key == "" || strings.ContainsAny(key, " \t") {
			continue
		}
		values[key] = unquote(strings.TrimSpace(value))
	}
	return values
}

func unquote(value string) string {
	if len(value) >= 2 {
		first, last := value[0], value[len(value)-1]
		if (first == '"' || first == '\'') && first == last {
			return value[1 : len(value)-1]
		}
	}
	return value
}

// LoadDotEnv reads <dir>/.env. A variable that already exists in the environment (lookup) is left
// out: what the person typed in the terminal wins over the file.
func LoadDotEnv(dir string, lookup func(string) (string, bool)) map[string]string {
	file, err := os.Open(filepath.Join(dir, ".env"))
	if err != nil {
		return map[string]string{}
	}
	defer file.Close()
	values := ParseDotEnv(file)
	for key := range values {
		if _, set := lookup(key); set {
			delete(values, key)
		}
	}
	return values
}

// FreePort returns the first port from start (up to 50 above it) that nobody listens on. The server
// listens on every interface and Vite on the loopback one, so a port is free only when both work:
// on some systems the loopback bind succeeds even while another process holds the port on all
// interfaces.
func FreePort(start int) (int, error) {
	for port := start; port <= start+50; port++ {
		if canListen(":"+strconv.Itoa(port)) && canListen("127.0.0.1:"+strconv.Itoa(port)) {
			return port, nil
		}
	}
	return 0, fmt.Errorf("no free port between %d and %d", start, start+50)
}

func canListen(address string) bool {
	listener, err := net.Listen("tcp", address)
	if err != nil {
		return false
	}
	_ = listener.Close()
	return true
}

// Plan is what the development command decided: where everything runs.
type Plan struct {
	Root         string
	ServerPort   int
	DemoPort     int
	FakeModelURL string // empty when a real key is used
}

// ServerEnv builds the environment of the server. Values the person already gave (user) are kept;
// the rest get development defaults. Without a key the fake model is used.
func ServerEnv(plan Plan, user map[string]string) map[string]string {
	env := map[string]string{}
	for key, value := range user {
		env[key] = value
	}
	setDefault := func(key, value string) {
		if env[key] == "" {
			env[key] = value
		}
	}
	setDefault("PORT", strconv.Itoa(plan.ServerPort))
	// The development token is public: keep the server reachable from this machine only.
	setDefault("HOST", "127.0.0.1")
	demo := strconv.Itoa(plan.DemoPort)
	setDefault("ALLOWED_ORIGINS", "http://127.0.0.1:"+demo+",http://localhost:"+demo)
	setDefault("ADMIN_TOKEN", "dev-token")
	setDefault("DATA_DIR", filepath.Join(plan.Root, "server", ".data"))
	setDefault("WIDGET_DIR", filepath.Join(plan.Root, "widget", "dist"))
	if env["LLM_API_KEY"] == "" && plan.FakeModelURL != "" {
		env["LLM_API_KEY"] = FakeAPIKey
		env["LLM_BASE_URL"] = plan.FakeModelURL
	}
	return env
}

// FindRoot walks up from dir to the repository root: the folder that holds server/go.mod and
// widget/package.json.
func FindRoot(dir string) (string, error) {
	for current := dir; ; {
		if exists(filepath.Join(current, "server", "go.mod")) && exists(filepath.Join(current, "widget", "package.json")) {
			return current, nil
		}
		parent := filepath.Dir(current)
		if parent == current {
			return "", fmt.Errorf("the repository root (with server/go.mod and widget/package.json) was not found above %s", dir)
		}
		current = parent
	}
}

func exists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}

// FakeAPIKey is the placeholder key `npm run dev` gives the server when it runs on the fake model.
const FakeAPIKey = "fake-key-for-development"

// RequireRealModel fails unless a real API key is configured, in the environment (lookup) or in
// the .env file (dotenv). The dashboard synthesis writes prose from real feedback, so it must
// never run on the fake model.
func RequireRealModel(lookup func(string) (string, bool), dotenv map[string]string) error {
	key, _ := lookup("LLM_API_KEY")
	if strings.TrimSpace(key) == "" {
		key = dotenv["LLM_API_KEY"]
	}
	if key = strings.TrimSpace(key); key == "" || key == FakeAPIKey {
		return errors.New("this command needs a real language model: run `npm run setup` and choose the real model, or set LLM_API_KEY in .env or in your terminal")
	}
	return nil
}

// DashboardPath is where cmd/synthesize writes dashboard.html for these arguments: -out, or
// <data>/exports, where data is -data, then DATA_DIR (dataDirEnv), then .data. Relative paths are
// relative to serverDir, the folder the command runs in.
func DashboardPath(args []string, dataDirEnv, serverDir string) string {
	flags := flag.NewFlagSet("synthesize", flag.ContinueOnError)
	flags.SetOutput(io.Discard)
	data := flags.String("data", "", "")
	out := flags.String("out", "", "")
	_ = flags.Parse(args)

	dataDir := *data
	if dataDir == "" {
		dataDir = dataDirEnv
	}
	if dataDir == "" {
		dataDir = ".data"
	}
	outDir := *out
	if outDir == "" {
		outDir = filepath.Join(dataDir, "exports")
	}
	if !filepath.IsAbs(outDir) {
		outDir = filepath.Join(serverDir, outDir)
	}
	return filepath.Join(outDir, "dashboard.html")
}
