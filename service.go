package main

import (
	"context"
	"log/slog"
	"strings"

	"golang.org/x/sys/windows/svc"
	"golang.org/x/sys/windows/svc/eventlog"
)

type ServiceHandler struct {
	eventLogSourceName string
}

func (h *ServiceHandler) Execute(args []string, requests <-chan svc.ChangeRequest, changes chan<- svc.Status) (bool, uint32) {
	err := eventlog.InstallAsEventCreate(h.eventLogSourceName, eventlog.Info|eventlog.Warning|eventlog.Error)
	if err != nil && !strings.Contains(err.Error(), "registry key already exists") {
		return true, 666
	}

	elog, err := eventlog.Open(h.eventLogSourceName)
	if err != nil {
		return true, 667
	}
	defer elog.Close()

	slog.SetDefault(slog.New(NewEventLogHandler(elog, slog.LevelInfo)))

	serviceName := args[0]
	serviceToken := args[1]

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	go runServer(slog.Default(), ctx, serviceName, serviceToken)

	changes <- svc.Status{State: svc.Running, Accepts: svc.AcceptStop | svc.AcceptShutdown}

	for r := range requests {
		switch r.Cmd {
		case svc.Interrogate:
			changes <- r.CurrentStatus
		case svc.Stop, svc.Shutdown:
			changes <- svc.Status{State: svc.StopPending}
			return false, 0
		}
	}

	return false, 0
}

func runService(serviceName string, eventLogSourceName string) error {
	return svc.Run(serviceName, &ServiceHandler{
		eventLogSourceName: eventLogSourceName,
	})
}
