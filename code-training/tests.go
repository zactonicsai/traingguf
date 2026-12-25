package main

// Test programs.
//
// Every program this builder writes gets a test program next to it:
// main_test.go for main.go. It has two kinds of tests, and both come from
// the training data.
//
//   - TestProgram builds the program, types in the "input:" lines of its
//     examples and looks for their "output:" lines in what it prints.
//   - One test for every helper function the program uses that has "test:"
//     lines, such as area(3, 4) = 12. Each line is one input and output
//     pair for that function.
//
// When a request puts its own values into the blanks of an example, the
// output lines change with them. An output line carries over to such a
// program when it shows at least one of the blanks' own values and every
// number in it is one of those values: countUp's line "10" becomes "20" for
// "count to 20". A line with a number that the function works out, such as
// the 12 of an area, is only true for the example as written, so it is left
// out. Training runs every example with its blanks at both ends of their
// range and stops if a line that carries over is not printed.

import (
	"fmt"
	"go/ast"
	"go/format"
	"go/parser"
	"go/scanner"
	"go/token"
	"sort"
	"strconv"
	"strings"
	"unicode"
)

// testName returns the name of the test for a helper: area -> TestArea.
func testName(name string) string {
	for i, r := range name {
		return "Test" + string(unicode.ToUpper(r)) + name[i+len(string(r)):]
	}
	return "Test"
}

// parseChecks reads the "test:" lines of a helper function. Each line is a
// call of that function, an equals sign and the result: area(3, 4) = 12.
func parseChecks(fn *ast.FuncDecl, name string, lines []string) ([]check, error) {
	if fn == nil {
		return nil, fmt.Errorf("test lines belong on functions, not on %s", name)
	}
	if fn.Type.Results.NumFields() != 1 {
		return nil, fmt.Errorf("%s has test lines, so it must give back exactly one result", name)
	}
	inputs, anyNumber := fn.Type.Params.NumFields(), false
	if list := fn.Type.Params.List; len(list) > 0 {
		_, anyNumber = list[len(list)-1].Type.(*ast.Ellipsis)
	}
	var checks []check
	for _, line := range lines {
		bad := fmt.Errorf("test line %q of %s: write a call of %s, an equals sign and the result, such as %s(3, 4) = 12", line, name, name, name)
		if strings.ContainsAny(line, "`\t") {
			return nil, bad
		}
		// The equals sign that is not inside brackets or a text.
		var s scanner.Scanner
		fset := token.NewFileSet()
		s.Init(fset.AddFile("", fset.Base(), len(line)), []byte(line), nil, 0)
		at, depth := -1, 0
		for at < 0 {
			pos, tok, _ := s.Scan()
			if tok == token.EOF {
				break
			}
			switch tok {
			case token.LPAREN, token.LBRACK, token.LBRACE:
				depth++
			case token.RPAREN, token.RBRACK, token.RBRACE:
				depth--
			case token.ASSIGN:
				if depth == 0 {
					at = fset.Position(pos).Offset
				}
			}
		}
		if at < 0 {
			return nil, bad
		}
		call, err := parser.ParseExpr(line[:at])
		want, err2 := parser.ParseExpr(line[at+1:])
		if err != nil || err2 != nil {
			return nil, bad
		}
		made, isCall := call.(*ast.CallExpr)
		if !isCall {
			return nil, bad
		}
		if called, ok := made.Fun.(*ast.Ident); !ok || called.Name != name {
			return nil, fmt.Errorf("test line %q of %s: the call on the left must be a call of %s", line, name, name)
		}
		if !anyNumber && len(made.Args) != inputs {
			takes := "1 input"
			if inputs != 1 {
				takes = fmt.Sprintf("%d inputs", inputs)
			}
			return nil, fmt.Errorf("test line %q: %s takes %s, and this call gives it %d", line, name, takes, len(made.Args))
		}
		var c check
		for _, part := range []struct {
			to   *string
			expr ast.Expr
		}{{&c.call, call}, {&c.want, want}} {
			var b strings.Builder
			if err := format.Node(&b, token.NewFileSet(), part.expr); err != nil || strings.Contains(b.String(), "\n") {
				return nil, bad
			}
			*part.to = b.String()
		}
		// One spelling for every test line, so the pages, which cannot run
		// gofmt, write the same test program as this one.
		if tidy := c.call + " = " + c.want; tidy != strings.TrimSpace(line) {
			return nil, fmt.Errorf("test line %q of %s: write it as %q, with the spaces gofmt would use", line, name, tidy)
		}
		checks = append(checks, c)
	}
	return checks, nil
}

// expected returns the lines to look for in the output of example e when
// its blanks are set to values, which holds the new source text for each
// blank, or "" where the blank keeps its own value. As written, those are
// the example's output lines. With other values, they are the output lines
// that carry over, with the new values in them.
func (c *code) expected(e int, values []string) []string {
	ex := c.examples[e]
	source := c.decls[ex.decl]
	type swap struct{ old, new string }
	var texts []swap            // a text blank's own text, and the text that is there now
	numbers := map[int]string{} // a number blank's own number, and the number that is there now
	changed := false
	for i, b := range ex.blanks {
		was := source[b.at : b.at+b.size]
		now := was
		if i < len(values) && values[i] != "" {
			now = values[i]
		}
		changed = changed || now != was
		if b.text {
			old, _ := strconv.Unquote(was)
			new, _ := strconv.Unquote(now)
			texts = append(texts, swap{old, new})
		} else {
			n, _ := wholeNumber(was)
			numbers[n] = now
		}
	}
	if !changed {
		return ex.output
	}
	// A longer text is looked for first, in case one text is the start of another.
	sort.SliceStable(texts, func(a, b int) bool { return len(texts[a].old) > len(texts[b].old) })

	var out []string
	for _, line := range ex.output {
		var b strings.Builder
		shows, carries := false, true
	scan:
		for i := 0; i < len(line) && carries; {
			for _, t := range texts {
				if t.old != "" && strings.HasPrefix(line[i:], t.old) {
					b.WriteString(t.new)
					i += len(t.old)
					shows = true
					continue scan
				}
			}
			if line[i] < '0' || line[i] > '9' {
				b.WriteByte(line[i])
				i++
				continue
			}
			end := i
			for end < len(line) && line[end] >= '0' && line[end] <= '9' {
				end++
			}
			n, _ := wholeNumber(line[i:end])
			now, isBlank := numbers[n]
			if !isBlank { // a number the function worked out: only true as written
				carries = false
			}
			b.WriteString(now)
			i = end
			shows = true
		}
		// Two lines that have become the same line only need printing once.
		if carried := b.String(); shows && carries && (len(out) == 0 || out[len(out)-1] != carried) {
			out = append(out, carried)
		}
	}
	return out
}

// script returns what the test of a program does: the lines it types into
// the program, and the lines the program must then print, in that order.
func (c *code) script(steps []step) (typed, want []string) {
	for _, s := range steps {
		typed = append(typed, c.examples[s.ex].input...)
		want = append(want, c.expected(s.ex, s.values)...)
	}
	return typed, want
}

// quoteLine writes one line of text as a Go string.
func quoteLine(text string) string {
	return `"` + strings.NewReplacer(`\`, `\\`, `"`, `\"`, "\t", `\t`).Replace(text) + `"`
}

// list writes a list of texts as Go source, one to a line.
func list(name string, lines []string) string {
	if len(lines) == 0 {
		return "\t" + name + " := []string{}\n"
	}
	var b strings.Builder
	b.WriteString("\t" + name + " := []string{\n")
	for _, line := range lines {
		b.WriteString("\t\t" + quoteLine(line) + ",\n")
	}
	b.WriteString("\t}\n")
	return b.String()
}

// helperTest writes the test function for one helper from its test lines.
func helperTest(name string, checks []check) string {
	var b strings.Builder
	fmt.Fprintf(&b, "\n// %s checks %s with the examples from the training data.\nfunc %s(t *testing.T) {\n", testName(name), name, testName(name))
	for _, k := range checks {
		message := strings.ReplaceAll(k.call, "%", "%%") + " = %v, want " + strings.ReplaceAll(k.want, "%", "%%")
		fmt.Fprintf(&b, "\tif got := %s; got != %s {\n\t\tt.Errorf(%s, got)\n\t}\n", k.call, k.want, quoteLine(message))
	}
	b.WriteString("}\n")
	return b.String()
}

const testProgramHead = `package main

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
`

const testProgramBody = `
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
`

// writeTest writes the test program for the program that write gives for
// the same steps.
func (c *code) writeTest(steps []step) string {
	typed, want := c.script(steps)
	var b strings.Builder
	b.WriteString(testProgramHead)
	b.WriteString("\t// The lines typed into the program, and the lines it must then print.\n")
	b.WriteString(list("typed", typed))
	if len(want) == 0 {
		b.WriteString("\t// No output line of the training data is known to hold for these values,\n\t// so this test only checks that the program runs to its end.\n")
	}
	b.WriteString(list("want", want))
	b.WriteString(testProgramBody)

	// The helpers of the program that have test lines, in the order of the
	// program.
	used := map[int]bool{}
	for _, s := range steps {
		for _, d := range c.examples[s.ex].needs {
			used[d] = true
		}
	}
	for d := range c.decls {
		if used[d] && d < len(c.checks) && len(c.checks[d]) > 0 {
			b.WriteString(helperTest(c.names[d], c.checks[d]))
		}
	}
	return b.String()
}

// testNames lists the tests that writeTest writes for the steps.
func (c *code) testNames(steps []step) []string {
	names := []string{"TestProgram"}
	used := map[int]bool{}
	for _, s := range steps {
		for _, d := range c.examples[s.ex].needs {
			used[d] = true
		}
	}
	for d := range c.decls {
		if used[d] && d < len(c.checks) && len(c.checks[d]) > 0 {
			names = append(names, testName(c.names[d]))
		}
	}
	return names
}

// tested returns the declarations that have test lines.
func (c *code) tested() []int {
	var out []int
	for d, checks := range c.checks {
		if len(checks) > 0 {
			out = append(out, d)
		}
	}
	return out
}

// helperProgram writes, for training, one package with every helper that
// has test lines and what those helpers need, and the test file with all
// their tests. lineOf says which test line each line of the test file
// comes from, for readable messages.
func (c *code) helperProgram() (program, tests string, lineOf map[int]string) {
	include, imports := map[int]bool{}, map[string]bool{}
	for _, d := range c.tested() {
		include[d] = true
		for _, n := range c.needsOf[d] {
			include[n] = true
		}
		for _, line := range c.linesOf[d] {
			imports[line] = true
		}
	}
	var b strings.Builder
	b.WriteString("package main\n\n")
	switch lines := sortedImports(imports); len(lines) {
	case 0:
	case 1:
		b.WriteString("import " + lines[0] + "\n\n")
	default:
		b.WriteString("import (\n\t" + strings.Join(lines, "\n\t") + "\n)\n\n")
	}
	b.WriteString("func main() {}\n")
	for d, text := range c.decls {
		if include[d] {
			b.WriteString("\n" + text + "\n")
		}
	}

	lineOf = map[int]string{}
	var t strings.Builder
	t.WriteString("package main\n\nimport \"testing\"\n")
	for _, d := range c.tested() {
		at := strings.Count(t.String(), "\n") + 4 // the first "if got" line of this test
		for i, k := range c.checks[d] {
			for line := 0; line < 3; line++ {
				lineOf[at+3*i+line] = fmt.Sprintf("%s = %s", k.call, k.want)
			}
		}
		t.WriteString(helperTest(c.names[d], c.checks[d]))
	}
	return b.String(), t.String(), lineOf
}
