package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"syscall"
)

// RunCmd runs a command + arguments (cmd) with environment variables from env.
func RunCmd(cmd []string, env Environment) int {
	if len(cmd) == 0 {
		fmt.Fprintln(os.Stderr, "go-envdir: missing command")
		return 1
	}

	//nolint:gosec // The caller specifies the command and arguments
	child := exec.CommandContext(context.Background(), cmd[0], cmd[1:]...)
	child.Stdin = os.Stdin
	child.Stdout = os.Stdout
	child.Stderr = os.Stderr

	inherited := os.Environ()
	child.Env = make([]string, 0, len(inherited)+len(env))
	for _, variable := range inherited {
		name, _, _ := strings.Cut(variable, "=")
		if _, changed := env[name]; !changed {
			child.Env = append(child.Env, variable)
		}
	}
	for name, value := range env {
		if !value.NeedRemove {
			child.Env = append(child.Env, name+"="+value.Value)
		}
	}

	if err := child.Run(); err != nil {
		var exitErr *exec.ExitError
		if errors.As(err, &exitErr) {
			if status, ok := exitErr.Sys().(syscall.WaitStatus); ok && status.Signaled() {
				return 128 + int(status.Signal())
			}
			return exitErr.ExitCode()
		}
		fmt.Fprintln(os.Stderr, "go-envdir:", err)
		return 1
	}
	return 0
}
