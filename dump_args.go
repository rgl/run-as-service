package main

import (
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/urfave/cli/v3"
)

func dumpArgs(exitCode int) error {
	if codePage := getConsoleCodePage(); codePage != 0 {
		fmt.Printf("console_code_page: %d\n", codePage)
	}
	if consoleCharMap := getConsoleCharMap(0); consoleCharMap != nil {
		fmt.Printf("console_char_map: %s\n", consoleCharMap)
	}
	for _, env := range os.Environ() {
		parts := strings.SplitN(env, "=", 2)
		name := parts[0]
		var value string
		if len(parts) > 1 {
			value = parts[1]
		}
		fmt.Printf("env[%s]: %s\n", name, value)
		fmt.Printf("env[%s]: %x\n", name, value)
	}
	for n, arg := range os.Args {
		fmt.Printf("arg[%d]: %s\n", n, arg)
		fmt.Printf("arg[%d]: %x\n", n, arg)
	}
	fmt.Printf("stdin:\n")
	io.Copy(os.Stdout, os.Stdin)
	if exitCode != 0 {
		return cli.Exit("", exitCode)
	}
	return nil
}
