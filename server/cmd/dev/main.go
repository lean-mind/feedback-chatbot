// Command dev starts everything needed to work on the project with one command: the Go server,
// the widget demo (Vite) and, when no LLM_API_KEY is set, a fake language model. It only uses the
// standard library and runs the child programs directly (no make, no shell), so it behaves the
// same on macOS, Linux and Windows.
package main

import (
	"context"
	"fmt"
	"net"
	"net/http"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"runtime"
	"sync"
	"time"

	"github.com/lean-mind/feedback-chatbot/server/internal/cli"
	"github.com/lean-mind/feedback-chatbot/server/internal/devenv"
	"github.com/lean-mind/feedback-chatbot/server/internal/fakellm"
)

func main() {
	command := run
	if len(os.Args) > 1 {
		switch os.Args[1] {
		case "setup":
			command = setup
		case "server":
			command = runServer
		case "synthesize":
			command = synthesize
		case "export":
			command = exportData
		}
	}
	if err := command(); err != nil {
		fmt.Fprintln(os.Stderr, "dev:", err)
		os.Exit(1)
	}
}

// exportData runs cmd/export with the settings of the root .env (the shell wins), so the Notion
// token saved there is found, and with the terminal as input so it can ask where and what to
// export.
func exportData() error {
	workDir, err := os.Getwd()
	if err != nil {
		return err
	}
	root, err := devenv.FindRoot(workDir)
	if err != nil {
		return err
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	args := append([]string{"run", "./cmd/export"}, os.Args[2:]...)
	return runWithStdin(ctx, os.Stdin, filepath.Join(root, "server"), devenv.LoadDotEnv(root, lookupEnv), "go", args...)
}

// lookupEnv reads the terminal environment, where an empty variable counts as unset so it cannot
// hide the value in .env.
func lookupEnv(key string) (string, bool) {
	value, set := os.LookupEnv(key)
	return value, set && value != ""
}

// synthesize runs cmd/synthesize with the settings of the root .env (the shell wins), so the key
// saved by `npm run setup` and the Notion settings are found, and with the terminal as input so it
// can ask where to publish. It refuses to run without a real key: the prose must come from a real
// language model.
func synthesize() error {
	workDir, err := os.Getwd()
	if err != nil {
		return err
	}
	root, err := devenv.FindRoot(workDir)
	if err != nil {
		return err
	}
	settings := devenv.LoadDotEnv(root, lookupEnv)
	if err := devenv.RequireRealModel(lookupEnv, settings); err != nil {
		return err
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	args := append([]string{"run", "./cmd/synthesize"}, os.Args[2:]...)
	return runWithStdin(ctx, os.Stdin, filepath.Join(root, "server"), settings, "go", args...)
}

// setup asks which model to use. Without a terminal (CI, a pipe) there is nobody to ask, so it
// keeps the fake model and says how to change it.
func setup() error {
	workDir, err := os.Getwd()
	if err != nil {
		return err
	}
	root, err := devenv.FindRoot(workDir)
	if err != nil {
		return err
	}
	if !cli.IsTerminal(os.Stdin) {
		fmt.Println("No terminal to ask on: using the fake model. Copy .env.example to .env to use a real one.")
		return nil
	}
	return devenv.ConfigureModel(os.Stdin, os.Stdout, root)
}

func run() error { return develop(false) }

// runServer starts only the server (and the widget bundle it serves, at /widget/sirvi-feedback.js),
// to try the chatbot from another web on this machine. Any origin is allowed unless ALLOWED_ORIGINS
// is set, and the server listens on loopback only.
func runServer() error { return develop(true) }

func develop(serverOnly bool) error {
	workDir, err := os.Getwd()
	if err != nil {
		return err
	}
	root, err := devenv.FindRoot(workDir)
	if err != nil {
		return err
	}
	vite := filepath.Join(root, "widget", "node_modules", "vite", "bin", "vite.js")
	if _, err := os.Stat(vite); err != nil {
		return fmt.Errorf("the widget dependencies are not installed: run `npm run setup` first")
	}

	serverPort, err := devenv.FreePort(8080)
	if err != nil {
		return err
	}
	demoPort := 0
	if !serverOnly {
		if demoPort, err = devenv.FreePort(5180); err != nil {
			return err
		}
	}

	userEnv := devenv.LoadDotEnv(root, lookupEnv)
	for _, key := range []string{"PORT", "ALLOWED_ORIGINS", "ADMIN_TOKEN", "DATA_DIR", "WIDGET_DIR", "LLM_PROVIDER", "LLM_API_KEY", "LLM_BASE_URL", "LLM_MODEL"} {
		if value, set := os.LookupEnv(key); set && value != "" {
			userEnv[key] = value
		}
	}
	plan := devenv.Plan{Root: root, ServerPort: serverPort, DemoPort: demoPort, ServerOnly: serverOnly}
	if userEnv["LLM_API_KEY"] == "" {
		listener, err := net.Listen("tcp", "127.0.0.1:0")
		if err != nil {
			return err
		}
		go func() { _ = http.Serve(listener, fakellm.Handler()) }()
		plan.FakeModelURL = "http://" + listener.Addr().String()
	}
	serverEnv := devenv.ServerEnv(plan, userEnv)

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()

	binDir, err := os.MkdirTemp("", "sirvi-dev-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(binDir)
	binary := filepath.Join(binDir, "sirvi-feedback")
	if runtime.GOOS == "windows" {
		binary += ".exe"
	}

	fmt.Println("Building the server and the widget…")
	if err := runOnce(ctx, filepath.Join(root, "server"), nil, "go", "build", "-o", binary, "./cmd/sirvi-feedback"); err != nil {
		return fmt.Errorf("build the server: %w", err)
	}
	if err := runOnce(ctx, filepath.Join(root, "widget"), nil, "node", vite, "build", "--bypass-lock"); err != nil {
		return fmt.Errorf("build the widget: %w", err)
	}

	port := serverEnv["PORT"]
	demoURL := fmt.Sprintf("http://127.0.0.1:%d", demoPort)
	if serverOnly {
		fmt.Printf("\n  Server        http://127.0.0.1:%s/healthz\n  Widget        http://127.0.0.1:%s/widget/sirvi-feedback.js\n  Chat          http://127.0.0.1:%s/api/feedback/chat\n  Origins       %s\n  Admin token   %s  (header: Authorization: Bearer <token>)\n", port, port, port, serverEnv["ALLOWED_ORIGINS"], serverEnv["ADMIN_TOKEN"])
	} else {
		fmt.Printf("\n  Widget demo   %s\n  Server        http://127.0.0.1:%s/healthz\n  Admin token   %s  (header: Authorization: Bearer <token>)\n", demoURL, port, serverEnv["ADMIN_TOKEN"])
	}
	fmt.Printf("  Data          %s\n", serverEnv["DATA_DIR"])
	if plan.FakeModelURL != "" {
		fmt.Println("  Model         fake (set LLM_API_KEY in .env to use a real one)")
	} else {
		fmt.Println("  Model         real (LLM_API_KEY from .env or the environment)")
	}
	fmt.Println("\nCtrl+C stops everything.")

	viteEnv := map[string]string{"FEEDBACK_SERVER_URL": "http://127.0.0.1:" + port}
	var wg sync.WaitGroup
	failures := make(chan error, 2)
	start := func(name, dir string, env map[string]string, program string, args ...string) {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if err := runOnce(ctx, dir, env, program, args...); err != nil && ctx.Err() == nil {
				failures <- fmt.Errorf("%s stopped: %w", name, err)
				stop()
			}
		}()
	}
	start("server", filepath.Join(root, "server"), serverEnv, binary)
	if !serverOnly {
		start("widget demo", filepath.Join(root, "widget"), viteEnv, "node", vite,
			"--port", fmt.Sprint(demoPort), "--strictPort", "--bypass-lock")
	}

	<-ctx.Done()
	wg.Wait()
	select {
	case err := <-failures:
		return err
	default:
		return nil
	}
}

// runOnce runs a program until it ends or ctx is cancelled (interrupt first, kill after a grace
// period; Windows has no interrupt for child processes, so it is killed directly).
func runOnce(ctx context.Context, dir string, env map[string]string, program string, args ...string) error {
	return runWithStdin(ctx, nil, dir, env, program, args...)
}

// runWithStdin is runOnce with the given input, for tools that ask questions on the terminal.
func runWithStdin(ctx context.Context, stdin *os.File, dir string, env map[string]string, program string, args ...string) error {
	cmd := exec.CommandContext(ctx, program, args...)
	cmd.Dir = dir
	if stdin != nil {
		cmd.Stdin = stdin
	}
	cmd.Stdout, cmd.Stderr = os.Stdout, os.Stderr
	cmd.Env = os.Environ()
	for key, value := range env {
		cmd.Env = append(cmd.Env, key+"="+value)
	}
	cmd.Cancel = func() error {
		if runtime.GOOS == "windows" {
			return cmd.Process.Kill()
		}
		return cmd.Process.Signal(os.Interrupt)
	}
	cmd.WaitDelay = 5 * time.Second
	return cmd.Run()
}
