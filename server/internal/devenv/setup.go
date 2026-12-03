package devenv

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

// ConfigureModel asks which language model `npm run dev` should use and, for a real one, saves
// the key in <root>/.env (mode 0600, git-ignored). The fake model needs no file. An existing .env
// is never touched: it is the person's configuration.
func ConfigureModel(in io.Reader, out io.Writer, root string) error {
	envPath := filepath.Join(root, ".env")
	if _, err := os.Stat(envPath); err == nil {
		fmt.Fprintln(out, ".env already exists: keeping it. Edit it to change the model (see .env.example).")
		return nil
	}
	reader := bufio.NewReader(in)

	fmt.Fprintln(out, "\nWhich language model do you want to use in development?")
	fmt.Fprintln(out, "  1) Fake model: no account, canned replies. Good to try the whole flow.")
	fmt.Fprintln(out, "  2) Real model: you provide an API key.")
	choice, err := ask(reader, out, "Choose 1 or 2: ", func(answer string) bool { return answer == "1" || answer == "2" })
	if err != nil {
		return err
	}
	if choice == "1" {
		fmt.Fprintln(out, "Using the fake model. Run `npm run setup` again after creating a .env to change it.")
		return nil
	}

	fmt.Fprintln(out, "\nProvider:")
	fmt.Fprintln(out, "  1) DeepSeek (default)")
	fmt.Fprintln(out, "  2) OpenRouter")
	provider, err := ask(reader, out, "Choose 1 or 2: ", func(answer string) bool { return answer == "1" || answer == "2" })
	if err != nil {
		return err
	}
	key, err := ask(reader, out, "API key (it is saved only in .env, which Git ignores): ", validKey)
	if err != nil {
		return err
	}

	content := "LLM_API_KEY=" + key + "\n"
	if provider == "2" {
		content = "LLM_PROVIDER=openrouter\n" + content
	}
	if err := os.WriteFile(envPath, []byte(content), 0o600); err != nil {
		return fmt.Errorf("write .env: %w", err)
	}
	fmt.Fprintln(out, "Saved .env with your key. `npm run dev` will use the real model.")
	return nil
}

func validKey(answer string) bool {
	return answer != "" && !strings.ContainsAny(answer, " \t\"'#")
}

// ask repeats the question until the trimmed answer is accepted. It fails when the input ends, so
// a closed pipe cannot loop forever.
func ask(reader *bufio.Reader, out io.Writer, question string, accept func(string) bool) (string, error) {
	for {
		fmt.Fprint(out, question)
		line, err := reader.ReadString('\n')
		answer := strings.TrimSpace(line)
		if err != nil && (!errors.Is(err, io.EOF) || answer == "") {
			return "", errors.New("the input ended before the questions were answered")
		}
		if accept(answer) {
			return answer, nil
		}
		fmt.Fprintln(out, "That answer is not valid, try again.")
	}
}
