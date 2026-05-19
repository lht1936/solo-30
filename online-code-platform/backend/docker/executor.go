package docker

import (
	"bytes"
	"fmt"
	"os/exec"
	"strings"
	"time"
)

type ExecutionResult struct {
	Stdout   string `json:"stdout"`
	Stderr   string `json:"stderr"`
	ExitCode int    `json:"exitCode"`
	Duration string `json:"duration"`
}

type CodeExecutor struct{}

func NewCodeExecutor() (*CodeExecutor, error) {
	if err := checkDockerAvailable(); err != nil {
		return nil, err
	}
	return &CodeExecutor{}, nil
}

func checkDockerAvailable() error {
	cmd := exec.Command("docker", "--version")
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("docker is not available: %v", err)
	}
	return nil
}

func (e *CodeExecutor) ExecuteCode(language, code string) (*ExecutionResult, error) {
	startTime := time.Now()

	image, args, err := getDockerConfig(language, code)
	if err != nil {
		return nil, err
	}

	cmd := exec.Command("docker", append([]string{"run", "--rm", image}, args...)...)

	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	err = cmd.Run()
	exitCode := 0
	if err != nil {
		if exitErr, ok := err.(*exec.ExitError); ok {
			exitCode = exitErr.ExitCode()
		} else {
			return nil, err
		}
	}

	return &ExecutionResult{
		Stdout:   stdout.String(),
		Stderr:   stderr.String(),
		ExitCode: exitCode,
		Duration: time.Since(startTime).String(),
	}, nil
}

func getDockerConfig(language, code string) (image string, args []string, err error) {
	mirror := "registry.cn-hangzhou.aliyuncs.com/"
	switch language {
	case "python":
		return mirror + "library/python:3.11-slim", []string{"python", "-c", code}, nil
	case "javascript":
		return mirror + "library/node:18-alpine", []string{"node", "-e", code}, nil
	case "java":
		javaCode := escapeJavaCode(code)
		script := fmt.Sprintf("echo '%s' > Main.java && javac Main.java && java Main", javaCode)
		return mirror + "library/openjdk:17-jdk-slim", []string{"bash", "-c", script}, nil
	default:
		return "", nil, fmt.Errorf("unsupported language: %s", language)
	}
}

func escapeJavaCode(code string) string {
	code = strings.ReplaceAll(code, "\\", "\\\\")
	code = strings.ReplaceAll(code, "'", "'\\''")
	return code
}

func (e *CodeExecutor) Close() error {
	return nil
}
