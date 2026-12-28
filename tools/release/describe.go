package main

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

const longestRun = 30 * time.Second

func describe(folder string) error {
	version, err := reportedVersion(filepath.Join(folder, programFile))
	if err != nil {
		return err
	}
	info, err := infoOf(version)
	if err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(folder, infoFile), info, 0o644)
}

func reportedVersion(program string) (string, error) {
	program, err := filepath.Abs(program)
	if err != nil {
		return "", err
	}
	ctx, cancel := context.WithTimeout(context.Background(), longestRun)
	defer cancel()
	output, err := exec.CommandContext(ctx, program, "-version").Output()
	if err != nil {
		return "", fmt.Errorf("%s: %w", programFile, err)
	}
	return versionIn(string(output))
}

func versionIn(output string) (string, error) {
	words := strings.Fields(output)
	if len(words) != 1 {
		return "", fmt.Errorf("the program said %q, not a version", output)
	}
	return words[0], nil
}
