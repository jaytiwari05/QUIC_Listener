package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
)

var currentDir string

func init() {
	currentDir, _ = os.Getwd()
}

func executeShell(cmdLine string) string {
	cmdLine = strings.TrimSpace(cmdLine)
	if cmdLine == "" {
		return ""
	}

	if after, ok := strings.CutPrefix(cmdLine, "cd "); ok {
		return changeDir(after)
	}

	var cmd *exec.Cmd
	if runtime.GOOS == "windows" {
		cmd = exec.Command("cmd.exe", "/C", cmdLine)
	} else {
		cmd = exec.Command("/bin/sh", "-c", cmdLine)
	}
	cmd.Dir = currentDir

	output, err := cmd.CombinedOutput()
	if err != nil {
		return string(output) + err.Error() + "\n"
	}
	return string(output)
}

func changeDir(target string) string {
	target = strings.TrimSpace(target)

	if !filepath.IsAbs(target) {
		target = filepath.Join(currentDir, target)
	}
	target = filepath.Clean(target)

	info, err := os.Stat(target)
	if err != nil {
		return err.Error() + "\n"
	}
	if !info.IsDir() {
		return "not a directory: " + target + "\n"
	}

	currentDir = target
	return currentDir + "\n"
}
