package tools

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"os/exec"
	"strings"
	"time"

	openai "github.com/sashabaranov/go-openai"
)

const pythonImage = "python:3.13-slim"

type Python struct{}

func (Python) Definition() openai.FunctionDefinition {
	return definition("run_python", "Run a complete Python script you write for the task. Use the standard library and print the result. The script runs without network or access to host files.", `{
		"type": "object",
		"properties": {"code": {"type": "string", "description": "Complete Python source code"}},
		"required": ["code"],
		"additionalProperties": false
	}`)
}

func (Python) Run(ctx context.Context, arguments string) (string, error) {
	var args struct {
		Code string `json:"code"`
	}
	if err := json.Unmarshal([]byte(arguments), &args); err != nil {
		return "", fmt.Errorf("invalid Python arguments: %w", err)
	}
	if strings.TrimSpace(args.Code) == "" || len(args.Code) > 16*1024 {
		return "", fmt.Errorf("provide Python source between 1 byte and 16 KiB")
	}

	docker, err := exec.LookPath("docker")
	if err != nil {
		return "", fmt.Errorf("install Docker and pull %s to run Python", pythonImage)
	}
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	name := "testgent-python-" + rand.Text()
	cmd := exec.CommandContext(ctx, docker, "run",
		"--rm", "--interactive", "--pull=never", "--name", name,
		"--network=none", "--read-only",
		"--tmpfs", "/tmp:rw,noexec,nosuid,nodev,size=16m,mode=1777",
		"--cap-drop=ALL", "--security-opt=no-new-privileges", "--user=65534:65534",
		"--memory=128m", "--memory-swap=128m", "--cpus=1", "--pids-limit=32",
		"--log-driver=none", "--workdir=/tmp", "--entrypoint=/usr/bin/env",
		pythonImage, "-i", "PATH=/usr/local/bin:/usr/bin:/bin", "HOME=/tmp", "LANG=C.UTF-8",
		"/usr/bin/timeout", "--kill-after=1s", "5s", "python3", "-I", "-B", "-u", "-",
	)
	cmd.Stdin = strings.NewReader(args.Code)
	output := &scriptOutput{cancel: cancel}
	cmd.Stdout, cmd.Stderr = output, output
	err = cmd.Run()

	if ctx.Err() != nil {
		// Killing the Docker CLI does not necessarily stop its container.
		cleanupCtx, stop := context.WithTimeout(context.Background(), 3*time.Second)
		defer stop()
		_ = exec.CommandContext(cleanupCtx, docker, "rm", "-f", name).Run()
		if output.exceeded {
			return "", fmt.Errorf("Python output exceeded 8 KiB")
		}
		return "", fmt.Errorf("Python execution: %w", ctx.Err())
	}
	if err != nil {
		var exit *exec.ExitError
		if errors.As(err, &exit) && exit.ExitCode() == 124 {
			return "", fmt.Errorf("Python exceeded its 5-second runtime limit")
		}
		return "", fmt.Errorf("Python execution failed (%w)\n%s", err, strings.TrimSpace(output.buffer.String()))
	}
	return output.buffer.String(), nil
}

type scriptOutput struct {
	buffer   bytes.Buffer
	cancel   context.CancelFunc
	exceeded bool
}

func (output *scriptOutput) Write(data []byte) (int, error) {
	const maxOutput = 8 * 1024
	if len(data) > maxOutput-output.buffer.Len() {
		output.exceeded = true
		output.cancel()
		return len(data), nil
	}
	return output.buffer.Write(data)
}
