package main

import (
	"bytes"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

func checkDependencies(imagePath string, speakEnabled bool) error {
	needed := []string{"tesseract"}
	if strings.TrimSpace(imagePath) == "" {
		if os.Getenv("WAYLAND_DISPLAY") != "" {
			needed = append(needed, "slurp", "grim")
		} else {
			needed = append(needed, "maim", "slop")
		}
	}
	if speakEnabled {
		needed = append(needed, "edge-tts", "mpv")
	}

	for _, cmd := range needed {
		if _, err := exec.LookPath(cmd); err != nil {
			return fmt.Errorf("required dependency not found in PATH: %s", cmd)
		}
	}
	debugf("dependency check OK (speak=%v, image=%q)", speakEnabled, imagePath)
	return nil
}

func captureRegion() (string, func(), error) {
	geometry, err := selectRegionGeometry()
	if err != nil {
		return "", nil, err
	}
	return captureRegionFromGeometry(geometry)
}

func selectRegionGeometry() (string, error) {
	if os.Getenv("WAYLAND_DISPLAY") != "" {
		out, err := runCommandWithStdout("slurp")
		if err != nil {
			return "", fmt.Errorf("wayland region select failed: %v (%s)", err, strings.TrimSpace(out))
		}
		geometry := strings.TrimSpace(out)
		if geometry == "" {
			return "", fmt.Errorf("empty geometry from slurp")
		}
		return geometry, nil
	}

	out, err := runCommandWithStdout("slop", "-f", "%x,%y %wx%h")
	if err != nil {
		return "", fmt.Errorf("x11 region select failed: %v (%s)", err, strings.TrimSpace(out))
	}
	geometry := strings.TrimSpace(out)
	if geometry == "" {
		return "", fmt.Errorf("empty geometry from slop")
	}
	return geometry, nil
}

func captureRegionFromGeometry(geometry string) (string, func(), error) {
	tmpDir := filepath.Join(os.TempDir(), appTmpDirName)
	if err := os.MkdirAll(tmpDir, 0o755); err != nil {
		return "", nil, fmt.Errorf("could not create temp dir %s: %w", tmpDir, err)
	}

	tmp, err := os.CreateTemp(tmpDir, appName+"-*.png")
	if err != nil {
		return "", nil, err
	}
	path := tmp.Name()
	_ = tmp.Close()

	cleanup := func() { _ = os.Remove(path) }

	if os.Getenv("WAYLAND_DISPLAY") != "" {
		stderr, err := runCommand("grim", "-g", geometry, path)
		if err != nil {
			cleanup()
			return "", nil, fmt.Errorf("wayland capture failed: %v (%s)", err, strings.TrimSpace(stderr))
		}
		return path, cleanup, nil
	}

	stderr, err := runCommand("maim", "-g", geometry, path)
	if err != nil {
		cleanup()
		return "", nil, fmt.Errorf("x11 capture failed: %v (%s)", err, strings.TrimSpace(stderr))
	}
	return path, cleanup, nil
}

func runOCR(imagePath, langSpec string) (string, error) {
	cmd := exec.Command("tesseract", imagePath, "stdout", "-l", langSpec, "--psm", "6")
	var stdout bytes.Buffer
	var stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		return "", fmt.Errorf("%v (%s)", err, strings.TrimSpace(stderr.String()))
	}
	return normalizeOCRText(stdout.String()), nil
}

func normalizeOCRText(s string) string {
	s = strings.ReplaceAll(s, "\r\n", "\n")
	lines := strings.Split(s, "\n")
	out := make([]string, 0, len(lines))
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		out = append(out, line)
	}
	return strings.TrimSpace(strings.Join(out, "\n"))
}

func runCommand(name string, args ...string) (string, error) {
	debugf("exec: %s %s", name, strings.Join(args, " "))
	cmd := exec.Command(name, args...)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	cmd.Stdout = io.Discard
	err := cmd.Run()
	return stderr.String(), err
}

func runCommandWithStdout(name string, args ...string) (string, error) {
	debugf("exec: %s %s", name, strings.Join(args, " "))
	cmd := exec.Command(name, args...)
	var stdout bytes.Buffer
	var stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	err := cmd.Run()
	if err != nil {
		return stderr.String(), err
	}
	return stdout.String(), nil
}
