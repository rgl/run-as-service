package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"time"

	"github.com/coder/websocket"
	"github.com/coder/websocket/wsjson"
	"github.com/google/uuid"
	"github.com/urfave/cli/v3"
	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/svc"
	"golang.org/x/sys/windows/svc/mgr"
)

var (
	Version = "0.0.0-dev"
)

func main() {
	cmd := &cli.Command{
		Version: Version,
		Commands: []*cli.Command{
			{
				Name:  "run",
				Usage: "run a command as a windows service",
				Flags: []cli.Flag{
					&cli.StringFlag{
						Name:    "username",
						Usage:   "username (leave empty to execute as LocalSystem, aka NT AUTHORITY\\SYSTEM)",
						Sources: cli.EnvVars("RUN_AS_SERVICE_USERNAME"),
					},
					&cli.StringFlag{
						Name:    "password",
						Usage:   "username password",
						Sources: cli.EnvVars("RUN_AS_SERVICE_PASSWORD"),
					},
					&cli.IntFlag{
						Name:        "code-page",
						Usage:       "code page used to encode/decode the command input/output. use 65001 for utf-8. defaults to 0, which detects the console code page.",
						DefaultText: "0",
					},
					&cli.GenericFlag{
						Name:  "env",
						Value: new(EnvFlag),
						Usage: "set environment variables (format: --env NAME=value or --env NAME).",
					},
				},
				StopOnNthArg: new(1),
				Action: func(ctx context.Context, cmd *cli.Command) error {
					if cmd.NArg() == 0 {
						return cli.Exit("You must enter a command to run", 1)
					}
					username := cmd.String("username")
					if !strings.ContainsAny(username, "\\@") {
						username = ".\\" + username
					}
					password := cmd.String("password")
					commandCodePage := cmd.Int("code-page")
					commandName := cmd.Args().First()
					commandArgs := cmd.Args().Tail()
					envFlag, ok := cmd.Generic("env").Get().(*EnvFlag)
					if !ok {
						return fmt.Errorf("unexpected type for env flag")
					}
					commandEnv := envFlag.ToEnv()

					return run(ctx, username, password, commandCodePage, commandEnv, commandName, commandArgs)
				},
			},
			{
				Name:     "run-service",
				Usage:    "run a command as a windows service",
				Category: "internal",
				Flags: []cli.Flag{
					&cli.StringFlag{
						Name:     "service-name",
						Required: true,
					},
					&cli.StringFlag{
						Name:     "event-log-source-name",
						Required: true,
					},
				},
				Action: func(ctx context.Context, cmd *cli.Command) error {
					serviceName := cmd.String("service-name")
					eventLogSourceName := cmd.String("event-log-source-name")

					return runService(serviceName, eventLogSourceName)
				},
			},
			{
				Name:     "dump-args",
				Usage:    "dump args",
				Category: "internal",
				Flags: []cli.Flag{
					&cli.IntFlag{
						Name:        "exit-code",
						DefaultText: "0",
					},
				},
				Action: func(ctx context.Context, cmd *cli.Command) error {
					exitCode := cmd.Int("exit-code")

					return dumpArgs(exitCode)
				},
			},
		},
	}

	if err := cmd.Run(context.Background(), os.Args); err != nil {
		slog.Error("Fatal error", "err", err)
		os.Exit(1)
	}
}

func run(ctx context.Context, username string, password string, commandCodePage int, commandEnv []string, commandName string, commandArgs []string) error {
	executablePath, err := os.Executable()
	if err != nil {
		return fmt.Errorf("Failed to retrieve the current process executable path: %w", err)
	}
	executableName := strings.TrimSuffix(filepath.Base(executablePath), filepath.Ext(executablePath))
	serviceName := fmt.Sprintf("%s-%s", executableName, uuid.NewString())
	serviceToken := uuid.NewString()

	ctx, stop := signal.NotifyContext(ctx, os.Interrupt)
	defer stop()

	m, err := mgr.Connect()
	if err != nil {
		return err
	}
	defer m.Disconnect()

	s, err := m.OpenService(serviceName)
	if err == nil {
		s.Close()
		return fmt.Errorf("service '%s' already exists", serviceName)
	}

	serviceConfig := mgr.Config{
		ServiceType:      windows.SERVICE_WIN32_OWN_PROCESS,
		StartType:        mgr.StartManual,
		ErrorControl:     mgr.ErrorNormal,
		DisplayName:      serviceName,
		Description:      fmt.Sprintf("Running %s", commandName),
		ServiceStartName: username,
		Password:         password,
	}
	s, err = m.CreateService(
		serviceName,
		executablePath,
		serviceConfig,
		"run-service",
		"--service-name", serviceName,
		"--event-log-source-name", executableName)
	if err != nil {
		return fmt.Errorf("Failed to create service: %w", err)
	}
	defer s.Close()
	defer s.Delete()

	err = s.Start(serviceToken)
	if err != nil {
		return fmt.Errorf("Failed to start service: %w", err)
	}

	var c *websocket.Conn

	dialCtx, dialCancel := context.WithTimeout(ctx, 15*time.Second)
	defer dialCancel()

	for {
		socketName := fmt.Sprintf("%s.socket", serviceName)
		socketPath := fmt.Sprintf("C:\\Windows\\Temp\\%s", socketName)
		c, _, err = websocket.Dial(dialCtx, fmt.Sprintf("ws://%s/run", socketName), &websocket.DialOptions{
			HTTPHeader: http.Header{
				"Authorization": []string{serviceToken},
			},
			HTTPClient: &http.Client{
				Transport: &http.Transport{
					DialContext: func(_ context.Context, _, _ string) (net.Conn, error) {
						return net.Dial("unix", socketPath)
					},
				},
				Timeout: 30 * time.Second,
			},
		})
		if err == nil {
			break
		}
		var syscallErr *os.SyscallError
		if !errors.As(err, &syscallErr) || syscallErr.Syscall != "connect" {
			return fmt.Errorf("Failed to connect to service socket: %w", err)
		}
		if ctx.Err() != nil {
			return fmt.Errorf("Context cancelled while connecting to service socket: %w", err)
		}
		time.Sleep(100 * time.Millisecond)
	}

	defer c.CloseNow()

	commandWorkingDirectory, err := os.Getwd()
	if err != nil {
		return fmt.Errorf("Failed to get the current working directory: %w", err)
	}

	// TODO support stdin.
	err = wsjson.Write(ctx, c, RunCommandMessage{
		Name:             commandName,
		Args:             commandArgs,
		Env:              commandEnv,
		WorkingDirectory: commandWorkingDirectory,
		CodePage:         commandCodePage,
	})
	if err != nil {
		return fmt.Errorf("Failed to run command: %w", err)
	}

	events := make(chan CommandEvent, 100)

	go func() {
		defer close(events)

		for {
			var event CommandEvent
			err := wsjson.Read(ctx, c, &event)
			if err != nil {
				var closeErr *websocket.CloseError
				if errors.As(err, &closeErr) && closeErr.Code != websocket.StatusNormalClosure {
					events <- CommandEvent{
						Type:  "error",
						Error: err,
					}
				}
				return
			}
			events <- event
		}
	}()

	ticker := time.NewTicker(5 * time.Second)
	defer ticker.Stop()

	exitCode := 1

	queryService := func() error {
		status, err := s.Query()
		if err != nil {
			return fmt.Errorf("Failed to query service status: %w", err)
		}
		if status.State == svc.Stopped {
			if status.ServiceSpecificExitCode != 0 {
				return fmt.Errorf("Service stopped with exit code: %d", status.ServiceSpecificExitCode)
			}
			if status.Win32ExitCode != 0 {
				return fmt.Errorf("Service stopped with win32 exit code: %d", status.Win32ExitCode)
			}
			return cli.Exit("", exitCode)
		}
		return nil
	}

	for {
		select {
		case <-ctx.Done():
			s.Control(svc.Stop)
			err := queryService()
			if err != nil {
				return err
			}
			time.Sleep(200 * time.Millisecond)

		case event, ok := <-events:
			if !ok {
				s.Control(svc.Stop)
				err := queryService()
				if err != nil {
					return err
				}
				time.Sleep(200 * time.Millisecond)
			}
			switch event.Type {
			case "stdout":
				fmt.Println(event.Line)
			case "stderr":
				fmt.Fprintln(os.Stderr, event.Line)
			case "exit":
				exitCode = event.ExitCode
			case "error":
				fmt.Fprintf(os.Stderr, "ERROR: %s\n", event.Error)
			}

		case <-ticker.C:
			err := queryService()
			if err != nil {
				return err
			}
		}
	}
}
