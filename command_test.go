package main

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"strings"
	"testing"

	"github.com/sergi/go-diff/diffmatchpatch"
)

func getFormattedError(err error) string {
	var sb strings.Builder
	for i := 1; err != nil; i++ {
		fmt.Fprintf(&sb, "[%d] %T: %v\n", i, err, err)
		err = errors.Unwrap(err)
	}
	return sb.String()
}

func TestRunCommandDumpArgs(t *testing.T) {
	consoleCodePage := getConsoleCodePage()
	consoleChapMap := getConsoleCharMap(0)
	argText := "Example argument áéíóúàèìòù"
	stdinText := "Example stdin áéíóúàèìòù"
	expected := fmt.Sprintf(`stderr:
stdout: console_code_page: %d
stdout: console_char_map: %s
stdout: arg[0]: .\run-as-service.exe
stdout: arg[1]: dump-args
stdout: arg[2]: --exit-code=123
stdout: arg[3]: %s
stdout: stdin:
stdout: %s
exit: 123
`,
		consoleCodePage,
		consoleChapMap,
		argText,
		stdinText)
	workingDirectory, err := os.Getwd()
	if err != nil {
		t.Fatalf("Failed to get the current working directory: %s", err)
	}
	events, err := RunCommand(
		t.Context(),
		65001,
		workingDirectory,
		nil,
		stdinText,
		".\\run-as-service.exe",
		"dump-args",
		"--exit-code=123",
		argText)
	if err != nil {
		t.Fatal(err)
	}
	var stdout, stderr strings.Builder
	for event := range events {
		switch event.Type {
		case "stdout":
			if event.Line != "" {
				fmt.Fprintf(&stdout, "%s: %s\n", event.Type, event.Line)
			} else {
				fmt.Fprintf(&stdout, "%s:\n", event.Type)
			}
		case "stderr":
			if event.Line != "" {
				fmt.Fprintf(&stderr, "%s: %s\n", event.Type, event.Line)
			} else {
				fmt.Fprintf(&stderr, "%s:\n", event.Type)
			}
		case "exit":
			fmt.Fprintf(&stdout, "%s: %d\n", event.Type, event.ExitCode)
		case "error":
			fmt.Fprintf(&stdout, "%s: %s\n", event.Type, event.Error)
		}
	}
	stderr.WriteString(stdout.String())
	actual := stderr.String()
	if expected != actual {
		dmp := diffmatchpatch.New()
		diffs := dmp.DiffMain(expected, actual, true)
		unified := dmp.DiffPrettyText(diffs)
		t.Errorf("Differences:\n%s", unified)
	}
}

func TestRunCommandNonExistentCommand(t *testing.T) {
	workingDirectory, err := os.Getwd()
	if err != nil {
		t.Fatalf("Failed to get the current working directory: %s", err)
	}
	events, err := RunCommand(t.Context(), 65001, workingDirectory, nil, "", ".\\non-existent-command.exe")
	if err == nil {
		t.Error("expected an error, but got none.")
	}
	var pathError *fs.PathError
	if !errors.As(err, &pathError) {
		t.Errorf("expected a fs.PathError error, but got:\n%s", getFormattedError(err))
	}
	if events != nil {
		t.Error("expected events to be nil, but got non-nil value.")
	}
}
