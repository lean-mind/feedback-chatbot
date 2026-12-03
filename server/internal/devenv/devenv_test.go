package devenv

import (
	"net"
	"os"
	"path/filepath"
	"runtime"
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

func configure(t *testing.T, input string, existingEnv string) (string, string, error) {
	t.Helper()
	root := t.TempDir()
	if existingEnv != "" {
		if err := os.WriteFile(filepath.Join(root, ".env"), []byte(existingEnv), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	var out strings.Builder
	err := ConfigureModel(strings.NewReader(input), &out, root)
	written, _ := os.ReadFile(filepath.Join(root, ".env"))
	return string(written), out.String(), err
}

func TestConfigureModelFakeWritesNothing(t *testing.T) {
	written, out, err := configure(t, "1\n", "")
	if err != nil {
		t.Fatal(err)
	}
	if written != "" {
		t.Errorf("the fake model needs no .env, got %q", written)
	}
	if !strings.Contains(out, "fake") {
		t.Errorf("the prompt should explain the fake option: %q", out)
	}
}

func TestConfigureModelRealSavesTheKeyPrivately(t *testing.T) {
	root := t.TempDir()
	var out strings.Builder
	if err := ConfigureModel(strings.NewReader("2\n1\n  sk-abc  \n"), &out, root); err != nil {
		t.Fatal(err)
	}
	written, _ := os.ReadFile(filepath.Join(root, ".env"))
	if !strings.Contains(string(written), "LLM_API_KEY=sk-abc\n") {
		t.Errorf(".env = %q, want the trimmed key", written)
	}
	if strings.Contains(string(written), "LLM_PROVIDER") {
		t.Errorf("deepseek is the default and needs no LLM_PROVIDER: %q", written)
	}
	if info, _ := os.Stat(filepath.Join(root, ".env")); runtime.GOOS != "windows" && info.Mode().Perm() != 0o600 {
		t.Errorf("mode = %v, want 0600: it holds a secret", info.Mode().Perm())
	}
	if strings.Contains(out.String(), "sk-abc") {
		t.Errorf("the key must not be echoed back: %q", out.String())
	}
}

func TestConfigureModelOtherProvider(t *testing.T) {
	written, _, err := configure(t, "2\n2\nsk-or\n", "")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(written, "LLM_PROVIDER=openrouter\n") || !strings.Contains(written, "LLM_API_KEY=sk-or\n") {
		t.Errorf(".env = %q", written)
	}
}

func TestConfigureModelAsksAgainOnInvalidAnswers(t *testing.T) {
	written, _, err := configure(t, "x\n3\n2\n\n1\nhas space\nsk-ok\n", "")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(written, "LLM_API_KEY=sk-ok\n") {
		t.Errorf(".env = %q", written)
	}
}

func TestConfigureModelKeepsAnExistingEnv(t *testing.T) {
	written, out, err := configure(t, "", "LLM_API_KEY=mine\n")
	if err != nil {
		t.Fatal(err)
	}
	if written != "LLM_API_KEY=mine\n" {
		t.Errorf("an existing .env must not be touched: %q", written)
	}
	if !strings.Contains(out, ".env") {
		t.Errorf("should say it kept the file: %q", out)
	}
}

func TestConfigureModelStopsWhenInputEnds(t *testing.T) {
	if _, _, err := configure(t, "2\n", ""); err == nil {
		t.Error("an input that ends in the middle of the questions must be an error, not a loop")
	}
}

func lookupOf(values map[string]string) func(string) (string, bool) {
	return func(key string) (string, bool) { value, ok := values[key]; return value, ok }
}

// Commands that need the language model (the dashboard synthesis) must never run on the fake one.
func TestRequireRealModel(t *testing.T) {
	cases := []struct {
		name   string
		shell  map[string]string
		dotenv map[string]string
		ok     bool
	}{
		{"key in the shell", map[string]string{"LLM_API_KEY": "sk-real"}, nil, true},
		{"key in .env", nil, map[string]string{"LLM_API_KEY": "sk-real"}, true},
		{"no key anywhere", nil, nil, false},
		{"empty key", map[string]string{"LLM_API_KEY": "  "}, nil, false},
		{"the development fake key", map[string]string{"LLM_API_KEY": FakeAPIKey}, nil, false},
		{"empty shell key does not hide the .env one", map[string]string{"LLM_API_KEY": ""}, map[string]string{"LLM_API_KEY": "sk-real"}, true},
	}
	for _, c := range cases {
		err := RequireRealModel(lookupOf(c.shell), c.dotenv)
		if (err == nil) != c.ok {
			t.Errorf("%s: err = %v, want ok=%v", c.name, err, c.ok)
		}
		if err != nil && !strings.Contains(err.Error(), "npm run setup") {
			t.Errorf("%s: the error must say how to fix it: %v", c.name, err)
		}
	}
}

func TestDashboardPath(t *testing.T) {
	server := filepath.Join(string(filepath.Separator), "repo", "server")
	abs := filepath.Join(string(filepath.Separator), "elsewhere")
	cases := []struct {
		name    string
		args    []string
		dataEnv string
		want    string
	}{
		{"defaults", nil, "", filepath.Join(server, ".data", "exports", "dashboard.html")},
		{"DATA_DIR", nil, abs, filepath.Join(abs, "exports", "dashboard.html")},
		{"-data is relative to the server folder", []string{"-data", ".data/demo"}, "", filepath.Join(server, ".data", "demo", "exports", "dashboard.html")},
		{"-data wins over DATA_DIR", []string{"--data=" + abs}, "/other", filepath.Join(abs, "exports", "dashboard.html")},
		{"-out", []string{"-data", ".data/demo", "-out", abs}, "", filepath.Join(abs, "dashboard.html")},
		{"unknown flags fall back to the defaults", []string{"-nope"}, "", filepath.Join(server, ".data", "exports", "dashboard.html")},
	}
	for _, c := range cases {
		if got := DashboardPath(c.args, c.dataEnv, server); got != c.want {
			t.Errorf("%s: got %s, want %s", c.name, got, c.want)
		}
	}
}
