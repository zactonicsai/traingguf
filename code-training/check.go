package main

// Proving that the programs work: every example's program is compiled, then
// run with the example's input lines, and its output is compared with the
// example's output lines. A function with blanks is also compiled and run
// with every number at its smallest and at its largest, and with awkward
// text, so a filled-in program is not a leap of faith. The pieces are also
// run together in one main, each of them twice, because that is how the
// writer uses them.
//
// Two more things are proved here for the test programs (tests.go). Every
// helper function with "test:" lines is run against them. And the output
// lines that carry over to a filled-in program are looked for in what the
// example prints with its blanks at both ends of their range.

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strconv"
	"strings"
	"time"
)

// How long one program may run when it is checked.
var checkTimeout = 10 * time.Second

func (c *code) verify(log io.Writer) error {
	if _, err := exec.LookPath("go"); err != nil {
		return errors.New("the go command was not found, so the examples can't be compiled and run; run setup first")
	}
	dir, err := os.MkdirTemp("", "code-check-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(dir)

	// One small program per example, all in one throwaway module, plus two
	// more for each example with blanks.
	type try struct {
		ex     int
		name   string
		values []string // what the blanks are set to; nil for the example as written
	}
	var tries []try
	files := map[string]string{"go.mod": "module check\n\ngo 1.21\n"}
	for i, ex := range c.examples {
		name := fmt.Sprintf("p%02d_%s", i+1, ex.name)
		tries = append(tries, try{i, name, nil})
		files[filepath.Join(name, "main.go")] = c.program([]int{i})
		if len(ex.blanks) == 0 {
			continue
		}
		for j, values := range ex.edgeValues() {
			edge := name + []string{"-low", "-high"}[j]
			tries = append(tries, try{i, edge, values})
			files[filepath.Join(edge, "main.go")] = c.filled([]int{i}, map[int][]string{i: values})
		}
	}
	// All the pieces in one main, twice over, with awkward text.
	together := try{ex: -1, name: "p00_piecesTogether"}
	var typed []string
	var steps []step
	if c.funcs < len(c.examples) {
		for round := 0; round < 2; round++ {
			for e := c.funcs; e < len(c.examples); e++ {
				steps = append(steps, step{e, c.examples[e].edgeValues()[round]})
				typed = append(typed, c.examples[e].input...)
			}
		}
		tries = append(tries, together)
		files[filepath.Join(together.name, "main.go")] = c.write(steps)
	}
	// The helper functions that have test lines, with their tests.
	const helpers = "helpers"
	var testLine map[int]string
	if len(c.tested()) > 0 {
		program, tests, lineOf := c.helperProgram()
		files[filepath.Join(helpers, "main.go")], files[filepath.Join(helpers, "main_test.go")], testLine = program, tests, lineOf
	}
	bin := filepath.Join(dir, "bin")
	if err := os.Mkdir(bin, 0o755); err != nil {
		return err
	}
	for name, text := range files {
		path := filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			return err
		}
		if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
			return err
		}
	}

	fmt.Fprintf(log, "checking %d programs: compiling...\n", len(tries))
	for _, args := range [][]string{{"vet", "./..."}, {"build", "-o", bin, "./..."}} {
		cmd := exec.Command("go", args...)
		cmd.Dir = dir
		cmd.Env = append(os.Environ(), "GOFLAGS=", "GOWORK=off")
		if out, err := cmd.CombinedOutput(); err != nil {
			if found := helperLine.FindStringSubmatch(string(out)); found != nil {
				n, _ := strconv.Atoi(found[1])
				return fmt.Errorf("a test line does not fit its function:\n  %s: %s\nA test line is a call of the function and the result it must give, such as area(3, 4) = 12", testLine[n], strings.TrimSpace(found[2]))
			}
			hint := ""
			if strings.Contains(string(out), together.name) {
				hint = "\nThe pieces must work together in one main, each of them twice. A piece that makes a variable with := cannot run twice; set a variable declared outside it with = instead."
			}
			return fmt.Errorf("a program does not compile:\n%s%s\nTo see the line in the examples file, run: go vet ./examples", readable(string(out)), hint)
		}
	}

	// The test lines of the helper functions.
	if tested := c.tested(); len(tested) > 0 {
		count := 0
		for _, d := range tested {
			count += len(c.checks[d])
		}
		fmt.Fprintf(log, "checking %d test lines of %d helper functions: running them...\n", count, len(tested))
		ctx, cancel := context.WithTimeout(context.Background(), 12*checkTimeout)
		cmd := exec.CommandContext(ctx, "go", "test", "-count=1", "./"+helpers)
		cmd.Dir = dir
		cmd.Env = append(os.Environ(), "GOFLAGS=", "GOWORK=off")
		out, err := cmd.CombinedOutput()
		timedOut := ctx.Err() != nil
		cancel()
		switch failed := failedCheck.FindAllStringSubmatch(string(out), -1); {
		case timedOut:
			return fmt.Errorf("the test lines of the helper functions were still running after %v; check for a loop that never ends", 12*checkTimeout)
		case len(failed) > 0:
			var lines []string
			for _, f := range failed {
				lines = append(lines, "  "+f[1])
			}
			return fmt.Errorf("a helper function does not give the result its test line says:\n%s\nFix the function, or the test line, in the examples file", strings.Join(lines, "\n"))
		case err != nil:
			return fmt.Errorf("the test lines of the helper functions could not be run (%v):\n%s", err, tail(string(out)))
		}
	}

	fmt.Fprintf(log, "checking %d programs: running each with its input...\n", len(tries))
	for _, t := range tries {
		ex := example{name: "the pieces together in one main", input: typed}
		if t.ex >= 0 {
			ex = c.examples[t.ex]
		}
		exe := filepath.Join(bin, t.name)
		if runtime.GOOS == "windows" {
			exe += ".exe"
		}
		stdin := ""
		if len(ex.input) > 0 {
			stdin = strings.Join(ex.input, "\n") + "\n"
		}
		ctx, cancel := context.WithTimeout(context.Background(), checkTimeout)
		cmd := exec.CommandContext(ctx, exe)
		cmd.Stdin = strings.NewReader(stdin)
		out, err := cmd.CombinedOutput()
		timedOut := ctx.Err() != nil
		cancel()
		printed := strings.ReplaceAll(string(out), "\r\n", "\n")
		who := ex.name
		if t.values != nil {
			who += " with its blanks set to " + strings.Join(t.values, " and ")
		}
		switch {
		case timedOut:
			return fmt.Errorf("%s was still running after %v; check for a loop that never ends", who, checkTimeout)
		case err != nil:
			return fmt.Errorf("%s stopped with an error (%v). It printed:\n%s", who, err, tail(printed))
		case t.values != nil || t.ex < 0:
			// The output lines describe the example as written. With other
			// values, the lines that carry over must still be printed: a test
			// program will look for them.
			var want []string
			if t.ex < 0 {
				_, want = c.script(steps)
			} else {
				want = c.expected(t.ex, t.values)
			}
			rest := printed
			for _, line := range want {
				at := strings.Index(rest, line)
				if at < 0 {
					return fmt.Errorf("%s should print %q, but it printed:\n%s\nAn output line that shows a blank's own value, and no other number, is used for every value a request can put into the blank. Make it true for these values too: change the line (the first or the last line the function prints works well), narrow the min and max of the blank, or take the line out", who, line, tail(printed))
				}
				rest = rest[at+len(line):]
			}
			continue
		}
		typed, rest := "with nothing typed in", printed
		if len(ex.input) > 0 {
			typed = fmt.Sprintf("after typing %q", ex.input)
		}
		for j, want := range ex.output {
			at := strings.Index(rest, want)
			if at < 0 {
				after := ""
				if j > 0 {
					after = fmt.Sprintf(" after %q", ex.output[j-1])
				}
				return fmt.Errorf("%s failed its check: %s it should print %q%s, but it printed:\n%s", ex.name, typed, want, after, printed)
			}
			rest = rest[at+len(want):]
		}
	}
	return nil
}

var (
	helperLine  = regexp.MustCompile(`(?m)^(?:vet: )?(?:\./)?helpers[/\\]main_test\.go:(\d+):(?:\d+:)?(.*)$`)
	failedCheck = regexp.MustCompile(`(?m)^\s+main_test\.go:\d+: (.*)$`)
	packageLine = regexp.MustCompile(`(?m)^# .*\n`)
	programPath = regexp.MustCompile(`(?:\./)?p\d+_(\w+)(-\w+)?[/\\]main\.go:(\d+):(?:\d+:)?`)
)

// tail keeps the end of long output, where the error is.
func tail(printed string) string {
	if lines := strings.Split(printed, "\n"); len(lines) > 12 {
		return "...\n" + strings.Join(lines[len(lines)-12:], "\n")
	}
	return printed
}

// readable turns the compiler's file names into function names.
func readable(out string) string {
	out = packageLine.ReplaceAllString(out, "")
	return strings.TrimSpace(programPath.ReplaceAllStringFunc(out, func(found string) string {
		m := programPath.FindStringSubmatch(found)
		if m[2] != "" {
			return fmt.Sprintf("  %s with its blanks filled in (line %s of its program):", m[1], m[3])
		}
		return fmt.Sprintf("  %s (line %s of its program):", m[1], m[3])
	}))
}
