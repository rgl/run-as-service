package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"os"

	"github.com/coder/websocket"
	"github.com/coder/websocket/wsjson"
)

type RunCommandMessage struct {
	Name             string   `json:"name"`
	Args             []string `json:"args"`
	Env              []string `json:"env,omitempty"`
	Stdin            string   `json:"stdin,omitempty"`
	CodePage         int      `json:"codePage,omitempty"`
	WorkingDirectory string   `json:"workingDirectory,omitempty"`
}

func runServer(logger *slog.Logger, ctx context.Context, serviceName string, token string) error {
	socketName := fmt.Sprintf("%s.socket", serviceName)
	socketPath := fmt.Sprintf("C:\\Windows\\Temp\\%s", socketName)
	listener, err := net.Listen("unix", socketPath)
	if err != nil {
		return fmt.Errorf("Failed to create Unix domain socket listener: %w", err)
	}
	defer func() {
		listener.Close()
		os.Remove(socketPath)
	}()

	mux := http.NewServeMux()

	server := &http.Server{
		Handler: mux,
		BaseContext: func(l net.Listener) context.Context {
			return ctx
		},
	}

	mux.HandleFunc("/run", func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != token {
			http.Error(w, http.StatusText(http.StatusUnauthorized), http.StatusUnauthorized)
			return
		}

		c, err := websocket.Accept(w, r, nil)
		if err != nil {
			logger.Error("Failed to accept WebSocket", "serviceName", serviceName, "err", err)
			http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
			return
		}
		defer c.CloseNow()

		var runCommandMessage RunCommandMessage
		err = wsjson.Read(ctx, c, &runCommandMessage)
		if err != nil {
			logger.Error("Failed to read message", "serviceName", serviceName, "err", err)
			c.Close(websocket.StatusInternalError, "failed to read message")
			return
		}

		events, err := RunCommand(
			ctx,
			runCommandMessage.CodePage,
			runCommandMessage.WorkingDirectory,
			runCommandMessage.Env,
			runCommandMessage.Stdin,
			runCommandMessage.Name,
			runCommandMessage.Args...)
		if err != nil {
			logger.Error("Failed to run command", "serviceName", serviceName, "err", err)
			err = wsjson.Write(ctx, c, CommandEvent{
				Type:  "error",
				Error: err,
			})
			if err != nil {
				logger.Error("Failed to write error message", "serviceName", serviceName, "err", err)
				c.Close(websocket.StatusInternalError, "failed to write error message")
				return
			}
			c.Close(websocket.StatusInternalError, "failed to run command")
			return
		}

		for event := range events {
			err = wsjson.Write(ctx, c, event)
			if err != nil {
				logger.Error("Failed to write message", "serviceName", serviceName, "err", err)
				c.Close(websocket.StatusInternalError, "failed to write message")
				return
			}
		}

		c.Close(websocket.StatusNormalClosure, "")
	})

	if err := server.Serve(listener); err != nil && !errors.Is(err, http.ErrServerClosed) {
		logger.Error("Server serve failed", "serviceName", serviceName, "err", err)
	}

	return nil
}
