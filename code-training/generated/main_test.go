package main

import (
	"context"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// TestProgram builds the program, types the input lines into it and checks
// that it prints the output lines, in this order.
func TestProgram(t *testing.T) {
	// The lines typed into the program, and the lines it must then print.
	typed := []string{}
	want := []string{
		"1",
		"30",
	}

	exe := filepath.Join(t.TempDir(), "program.exe")
	if out, err := exec.Command("go", "build", "-o", exe, ".").CombinedOutput(); err != nil {
		t.Fatalf("the program does not build: %v\n%s", err, out)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	run := exec.CommandContext(ctx, exe)
	run.Stdin = strings.NewReader(strings.Join(append(typed, ""), "\n"))
	out, err := run.CombinedOutput()
	if ctx.Err() != nil {
		t.Fatalf("the program was still running after 10 seconds. It printed:\n%s", out)
	}
	if err != nil {
		t.Fatalf("the program stopped with an error: %v. It printed:\n%s", err, out)
	}
	printed := strings.ReplaceAll(string(out), "\r\n", "\n")
	rest := printed
	for _, line := range want {
		at := strings.Index(rest, line)
		if at < 0 {
			t.Fatalf("the program should print %q, but it printed:\n%s", line, printed)
		}
		rest = rest[at+len(line):]
	}
}
