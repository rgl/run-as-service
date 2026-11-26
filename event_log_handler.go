package main

import (
	"context"
	"fmt"
	"log/slog"
	"strings"

	"golang.org/x/sys/windows/svc/eventlog"
)

type EventLogHandler struct {
	eventLog *eventlog.Log
	level    slog.Level
}

func NewEventLogHandler(eventLog *eventlog.Log, level slog.Level) *EventLogHandler {
	return &EventLogHandler{
		eventLog: eventLog,
		level:    level,
	}
}

func (h *EventLogHandler) Enabled(_ context.Context, level slog.Level) bool {
	return level >= h.level
}

func (h *EventLogHandler) Handle(_ context.Context, r slog.Record) error {
	var b strings.Builder
	b.WriteString(r.Message)
	r.Attrs(func(attr slog.Attr) bool {
		fmt.Fprintf(&b, " %s=%v", attr.Key, attr.Value.Any())
		return true
	})
	switch r.Level {
	case slog.LevelError:
		return h.eventLog.Error(1000, b.String())
	case slog.LevelWarn:
		return h.eventLog.Warning(1000, b.String())
	default:
		return h.eventLog.Info(1000, b.String())
	}
}

func (h *EventLogHandler) WithAttrs(attrs []slog.Attr) slog.Handler {
	return h
}

func (h *EventLogHandler) WithGroup(name string) slog.Handler {
	return h
}
