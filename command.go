package main

import (
	"bufio"
	"bytes"
	"context"
	"fmt"
	"io"
	"os"
	"os/exec"
	"sync"
	"time"

	"golang.org/x/text/encoding/charmap"
	"golang.org/x/text/transform"
)

type CommandEvent struct {
	Type     string `json:"type"`
	Line     string `json:"line"`
	Error    error  `json:"error,omitempty"`
	ExitCode int    `json:"exitCode,omitempty"`
}

func RunCommand(ctx context.Context, codePage int, workingDirectory string, env []string, stdin string, name string, args ...string) (<-chan CommandEvent, error) {
	events := make(chan CommandEvent, 100)

	cmd := exec.CommandContext(ctx, name, args...)
	cmd.WaitDelay = 2 * time.Second
	cmd.Dir = workingDirectory
	cmd.Env = append(os.Environ(), env...)

	consoleCharMap := getConsoleCharMap(codePage)

	if stdin != "" {
		if consoleCharMap != nil {
			cmd.Stdin = transform.NewReader(
				bytes.NewReader([]byte(stdin)),
				consoleCharMap.NewEncoder())
		} else {
			cmd.Stdin = bytes.NewReader([]byte(stdin))
		}
	}

	stdout, err := cmd.StdoutPipe()
	if err != nil {
		close(events)
		return nil, fmt.Errorf("stdout pipe: %w", err)
	}

	stderr, err := cmd.StderrPipe()
	if err != nil {
		close(events)
		return nil, fmt.Errorf("stderr pipe: %w", err)
	}

	if err := cmd.Start(); err != nil {
		close(events)
		return nil, fmt.Errorf("start command: %w", err)
	}

	go func() {
		defer close(events)

		var wg sync.WaitGroup

		wg.Go(func() {
			streamPipe(ctx, consoleCharMap, stdout, "stdout", events)
		})

		wg.Go(func() {
			streamPipe(ctx, consoleCharMap, stderr, "stderr", events)
		})

		wg.Wait()

		if err := cmd.Wait(); err != nil {
			if exitErr, ok := err.(*exec.ExitError); ok {
				events <- CommandEvent{Type: "exit", ExitCode: exitErr.ExitCode()}
			} else {
				events <- CommandEvent{Type: "error", Error: err}
			}
		} else {
			events <- CommandEvent{Type: "exit", ExitCode: 0}
		}
	}()

	return events, nil
}

func streamPipe(ctx context.Context, charMap *charmap.Charmap, pipe io.ReadCloser, eventType string, events chan<- CommandEvent) {
	defer pipe.Close()

	var scanner *bufio.Scanner

	if charMap != nil {
		scanner = bufio.NewScanner(
			transform.NewReader(
				pipe,
				charMap.NewDecoder()))
	} else {
		scanner = bufio.NewScanner(pipe)
	}

	scanner.Buffer(make([]byte, 0, 64*1024), 1024*1024)

	for scanner.Scan() {
		select {
		case <-ctx.Done():
			return
		case events <- CommandEvent{Type: eventType, Line: scanner.Text()}:
		}
	}

	if err := scanner.Err(); err != nil && ctx.Err() == nil {
		select {
		case <-ctx.Done():
		case events <- CommandEvent{Type: "error", Error: fmt.Errorf("%s scanner: %w", eventType, err)}:
		}
	}
}
