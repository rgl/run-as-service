package main

import (
	"fmt"
	"os"
	"strings"
)

type EnvFlag []string

func (e *EnvFlag) String() string {
	if e == nil || len(*e) == 0 {
		return ""
	}
	return strings.Join(*e, ", ")
}

func (e *EnvFlag) Set(value string) error {
	parts := strings.SplitN(value, "=", 2)

	name := strings.TrimSpace(parts[0])
	if name == "" {
		return fmt.Errorf("environment variable name cannot be empty")
	}

	if len(parts) > 1 {
		value := strings.TrimSpace(parts[1])
		*e = append(*e, fmt.Sprintf("%s=%s", name, value))
	} else {
		value := os.Getenv(name)
		*e = append(*e, fmt.Sprintf("%s=%s", name, value))
	}

	return nil
}

func (e *EnvFlag) Get() any {
	return e
}

func (e *EnvFlag) ToEnv() []string {
	return *e
}
