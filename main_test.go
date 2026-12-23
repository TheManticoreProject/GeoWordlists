package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestCLI(t *testing.T) {
	binary := filepath.Join(t.TempDir(), "GeoWordlists")
	if runtime.GOOS == "windows" {
		binary += ".exe"
	}
	if output, err := exec.Command("go", "build", "-o", binary, ".").CombinedOutput(); err != nil {
		t.Fatalf("build CLI: %v\n%s", err, output)
	}

	t.Run("meter shorthand, limit, and debug", func(t *testing.T) {
		path := filepath.Join(t.TempDir(), "nested", "cities.txt")
		output, err := exec.Command(binary, "-p", "75001", "-m", "1000", "--max-passwords", "1",
			"--debug", "--outputfile", path).CombinedOutput()
		if err != nil {
			t.Fatalf("run CLI: %v\n%s", err, output)
		}
		if !strings.Contains(string(output), "DEBUG: Found ") {
			t.Errorf("missing debug output:\n%s", output)
		}
		checkWordlist(t, path, "Paris 01\n")
	})

	t.Run("legacy flags and zero matches", func(t *testing.T) {
		path := filepath.Join(t.TempDir(), "cities.txt")
		output, err := exec.Command(binary, "-c", "0,0", "--meters", "1",
			"--no-variant", "--output-file", path).CombinedOutput()
		if err != nil {
			t.Fatalf("run CLI: %v\n%s", err, output)
		}
		if strings.Contains(string(output), "DEBUG:") {
			t.Errorf("unexpected debug output:\n%s", output)
		}
		checkWordlist(t, path, "")
	})

	for _, test := range []struct {
		name string
		args []string
	}{
		{name: "unknown postal code", args: []string{"-p", "00000", "-k", "1"}},
		{name: "zero radius", args: []string{"-p", "75001", "-k", "0"}},
		{name: "negative radius", args: []string{"-p", "75001", "-M", "-1"}},
		{name: "nonfinite coordinates", args: []string{"-c", "NaN,0", "-k", "1"}},
	} {
		t.Run(test.name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "cities.txt")
			const original = "existing content\n"
			if err := os.WriteFile(path, []byte(original), 0644); err != nil {
				t.Fatal(err)
			}
			args := append(test.args, "-o", path)
			output, err := exec.Command(binary, args...).CombinedOutput()
			if exit, ok := err.(*exec.ExitError); !ok || exit.ExitCode() != 1 {
				t.Fatalf("want exit status 1, got %v\n%s", err, output)
			}
			checkWordlist(t, path, original)
		})
	}

	t.Run("output errors", func(t *testing.T) {
		path := t.TempDir()
		blockedParent := filepath.Join(path, "file")
		if err := os.WriteFile(blockedParent, nil, 0644); err != nil {
			t.Fatal(err)
		}
		for _, outputPath := range []string{path, filepath.Join(blockedParent, "cities.txt")} {
			output, err := exec.Command(binary, "-p", "75001", "-k", "1", "-o", outputPath).CombinedOutput()
			if exit, ok := err.(*exec.ExitError); !ok || exit.ExitCode() != 1 {
				t.Fatalf("want exit status 1 for %q, got %v\n%s", outputPath, err, output)
			}
		}
	})
}

func checkWordlist(t *testing.T, path, want string) {
	t.Helper()
	got, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != want {
		t.Errorf("wordlist contains %q, want %q", got, want)
	}
}
