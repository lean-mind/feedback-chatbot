package devenv

import (
	"net"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestParseDotEnv(t *testing.T) {
	input := strings.Join([]string{
		"# a comment",
		"",
		"LLM_API_KEY=sk-123",
		"  PORT = 9000  ",
		`ADMIN_TOKEN="with spaces and # hash"`,
		"SINGLE='quoted'",
		"export EXPORTED=yes",
		"EMPTY=",
		"WITH_EQUALS=a=b=c",
		"NOT A LINE",
		"=novalue",
		"WIN=crlf\r",
	}, "\n")

	got := ParseDotEnv(strings.NewReader(input))

	want := map[string]string{
		"LLM_API_KEY": "sk-123", "PORT": "9000", "ADMIN_TOKEN": "with spaces and # hash",
		"SINGLE": "quoted", "EXPORTED": "yes", "EMPTY": "", "WITH_EQUALS": "a=b=c", "WIN": "crlf",
	}
	if len(got) != len(want) {
		t.Fatalf("got %d entries %v, want %d %v", len(got), got, len(want), want)
	}
	for k, v := range want {
		if got[k] != v {
			t.Errorf("%s = %q, want %q", k, got[k], v)
		}
	}
}

func TestLoadDotEnvKeepsWhatIsAlreadyInTheEnvironment(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, ".env"), []byte("FROM_FILE=file\nBOTH=file\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	env := LoadDotEnv(dir, func(name string) (string, bool) {
		if name == "BOTH" {
			return "shell", true
		}
		return "", false
	})
	if env["FROM_FILE"] != "file" {
		t.Errorf("FROM_FILE = %q", env["FROM_FILE"])
	}
	if _, present := env["BOTH"]; present {
		t.Error("a variable already set in the environment must win over the file")
	}
	if len(LoadDotEnv(t.TempDir(), func(string) (string, bool) { return "", false })) != 0 {
		t.Error("a missing .env is not an error: it just adds nothing")
	}
}

func TestFreePortSkipsBusyOnes(t *testing.T) {
	busy, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer busy.Close()
	start := busy.Addr().(*net.TCPAddr).Port

	got, err := FreePort(start)
	if err != nil {
		t.Fatal(err)
	}
	if got == start {
		t.Fatalf("FreePort returned the busy port %d", start)
	}
	if got < start || got > start+50 {
		t.Fatalf("FreePort = %d, want a port just above %d", got, start)
	}
}

func TestServerEnvGivesDevelopmentDefaultsAndRespectsTheUser(t *testing.T) {
	plan := Plan{ServerPort: 8081, DemoPort: 5181, Root: "/repo", FakeModelURL: ""}

	env := ServerEnv(plan, map[string]string{"LLM_API_KEY": "sk-real"})
	if env["PORT"] != "8081" || env["ALLOWED_ORIGINS"] != "http://127.0.0.1:5181,http://localhost:5181" {
		t.Errorf("ports and origins: %v", env)
	}
	if env["DATA_DIR"] != filepath.Join("/repo", "server", ".data") || env["WIDGET_DIR"] != filepath.Join("/repo", "widget", "dist") {
		t.Errorf("folders: %v", env)
	}
	if env["ADMIN_TOKEN"] != "dev-token" {
		t.Errorf("ADMIN_TOKEN = %q, want a development default so the exports work", env["ADMIN_TOKEN"])
	}
	if env["LLM_API_KEY"] != "sk-real" || env["LLM_BASE_URL"] != "" {
		t.Errorf("a real key must be used as it is: %v", env)
	}

	custom := ServerEnv(plan, map[string]string{"ADMIN_TOKEN": "mine", "DATA_DIR": "/elsewhere", "LLM_API_KEY": "k"})
	if custom["ADMIN_TOKEN"] != "mine" || custom["DATA_DIR"] != "/elsewhere" {
		t.Errorf("explicit values must not be overridden: %v", custom)
	}

	fake := ServerEnv(Plan{ServerPort: 8081, DemoPort: 5181, Root: "/repo", FakeModelURL: "http://127.0.0.1:18181"}, map[string]string{})
	if fake["LLM_BASE_URL"] != "http://127.0.0.1:18181" || fake["LLM_API_KEY"] == "" {
		t.Errorf("without a key the fake model is used: %v", fake)
	}
}

func TestFindRoot(t *testing.T) {
	root := t.TempDir()
	for _, dir := range []string{"server/cmd/dev", "widget"} {
		if err := os.MkdirAll(filepath.Join(root, dir), 0o750); err != nil {
			t.Fatal(err)
		}
	}
	for _, file := range []string{"server/go.mod", "widget/package.json"} {
		if err := os.WriteFile(filepath.Join(root, file), nil, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	got, err := FindRoot(filepath.Join(root, "server", "cmd", "dev"))
	if err != nil || got != root {
		t.Fatalf("FindRoot = %q, %v; want %q", got, err, root)
	}
	if _, err := FindRoot(t.TempDir()); err == nil {
		t.Fatal("outside the repository there is no root")
	}
}

// The server listens on every interface (":PORT"); a port held that way must count as busy even
// though binding the loopback address alone may succeed on some systems.
func TestFreePortSkipsPortsHeldOnAllInterfaces(t *testing.T) {
	busy, err := net.Listen("tcp", ":0")
	if err != nil {
		t.Fatal(err)
	}
	defer busy.Close()
	start := busy.Addr().(*net.TCPAddr).Port

	got, err := FreePort(start)
	if err != nil {
		t.Fatal(err)
	}
	if got == start {
		t.Fatalf("FreePort returned the port %d held on all interfaces", start)
	}
}

func TestServerEnvListensOnLoopbackOnlyUnlessAsked(t *testing.T) {
	plan := Plan{ServerPort: 8081, DemoPort: 5181, Root: "/repo"}
	if got := ServerEnv(plan, nil)["HOST"]; got != "127.0.0.1" {
		t.Errorf("HOST = %q, want 127.0.0.1: the development token must not be reachable from the network", got)
	}
	if got := ServerEnv(plan, map[string]string{"HOST": "0.0.0.0"})["HOST"]; got != "0.0.0.0" {
		t.Errorf("an explicit HOST must win, got %q", got)
	}
}
