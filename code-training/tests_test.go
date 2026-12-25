package main

import (
	"bytes"
	"go/format"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strings"
	"sync"
	"testing"
	"time"
)

// A helper with test lines, and a piece that prints what it gives back.
const doublePiece = `
// double returns twice a number.
//
// test: double(4) = 8
// test: double(0) = 0
func double(n int) int {
	return 2 * n
}

// sayDouble prints a text and twice a number.
//
// piece: yes
// label: print "Twice:" 4 doubled
// label: say "Twice:" and double 4
// blank: "Twice:"
// blank: 4
// output: Twice:
// output: 8
func sayDouble() {
	fmt.Println("Twice:", double(4))
}
`

var (
	shippedOnce sync.Once
	shippedM    *matcher
	shippedC    *code
)

// shipped returns the model trained from the shipped examples.
func shipped(t *testing.T) (*matcher, *code) {
	t.Helper()
	shippedOnce.Do(func() {
		c, err := parseFile(filepath.FromSlash(examplesFile))
		if err != nil {
			t.Fatal(err)
		}
		lines, _ := readFamilies(filepath.FromSlash(familiesFile))
		m, data := prepare(c, lines)
		m.train(data)
		c.trainPieces()
		shippedM, shippedC = m, c
	})
	return shippedM, shippedC
}

func TestTestLines(t *testing.T) {
	c := mustParse(t, sampleSource+doublePiece)
	var found []check
	for d, checks := range c.checks {
		if len(checks) > 0 {
			if c.names[d] != "double" || found != nil {
				t.Errorf("test lines on %s", c.names[d])
			}
			found = checks
		}
	}
	if want := []check{{"double(4)", "8"}, {"double(0)", "0"}}; !reflect.DeepEqual(found, want) {
		t.Errorf("checks: %+v", found)
	}
	// Test lines stay out of the program, like label lines.
	m, data := prepare(c, nil)
	m.train(data)
	c.trainPieces()
	if got, err := build(m, c, []string{`say "Twice:" and double 21`}, io.Discard); err != nil || strings.Contains(got, "test:") || !strings.Contains(got, "\tfmt.Println(\"Twice:\", double(21))\n") || !strings.Contains(got, "// double returns twice a number.\nfunc double(n int) int {") {
		t.Errorf("program: %v\n%s", err, got)
	}

	for name, k := range map[string]struct{ old, new, want string }{
		"no equals sign":   {"// test: double(4) = 8", "// test: double(4) is 8", "write a call of double, an equals sign and the result"},
		"not a call":       {"// test: double(4) = 8", "// test: 8 = 8", "write a call of double"},
		"another function": {"// test: double(4) = 8", `// test: ask("x") = 8`, "must be a call of double"},
		"too many inputs":  {"// test: double(4) = 8", "// test: double(4, 5) = 8", "double takes 1 input, and this call gives it 2"},
		"untidy":           {"// test: double(4) = 8", "// test: double( 4 )=8", `write it as "double(4) = 8", with the spaces gofmt would use`},
		"no result":        {"func double(n int) int {\n\treturn 2 * n\n}", "func double(n int) {\n}", "must give back exactly one result"},
		"on an example":    {"// label: say hello\n", "// label: say hello\n// test: sayHello() = 1\n", "sayHello has test lines, but they belong on helper functions"},
		"on a variable":    {"// keyboard reads what the user types.", "// keyboard reads what the user types.\n//\n// test: keyboard = 1", "test lines belong on functions, not on keyboard"},
		"name is taken":    {"double", "program", "would be named TestProgram"},
	} {
		src := sampleSource + doublePiece
		if name == "name is taken" {
			src = strings.ReplaceAll(src, k.old, k.new)
		} else {
			src = strings.Replace(src, k.old, k.new, 1)
		}
		if _, err := parseSource("functions.go", []byte(src)); err == nil || !strings.Contains(err.Error(), k.want) {
			t.Errorf("%s: got error %v, want one containing %q", name, err, k.want)
		}
	}
	// An equals sign inside a text or inside brackets is not the one that splits the line.
	tricky := strings.Replace(doublePiece, "// test: double(4) = 8", `// test: double(len("a=b")) = 6`, 1)
	if c := mustParse(t, sampleSource+tricky); !strings.Contains(c.writeTest([]step{{2, nil}}), `if got := double(len("a=b")); got != 6 {`) {
		t.Error("an equals sign inside a text split the test line")
	}
}

// Training runs the test lines, so a wrong helper or a wrong line is caught
// before any program is handed out.
func TestVerifyTestLines(t *testing.T) {
	defer func(old time.Duration) { checkTimeout = old }(checkTimeout)
	checkTimeout = 5 * time.Second
	var log strings.Builder
	if err := mustParse(t, sampleSource+doublePiece).verify(&log); err != nil || !strings.Contains(log.String(), "checking 2 test lines of 1 helper functions: running them...") {
		t.Errorf("good test lines: %v\n%s", err, log.String())
	}
	for name, k := range map[string]struct{ old, new, want string }{
		"wrong result":     {"// test: double(4) = 8", "// test: double(4) = 9", "a helper function does not give the result its test line says:\n  double(4) = 8, want 9"},
		"wrong function":   {"return 2 * n", "return 3 * n", "double(4) = 12, want 8"},
		"does not compile": {"// test: double(4) = 8", `// test: double("x") = 8`, "a test line does not fit its function:\n  double(\"x\") = 8:"},
	} {
		src := strings.Replace(sampleSource+doublePiece, k.old, k.new, 1)
		if name == "wrong function" { // keep the piece's own check out of the way
			src = strings.Replace(src, "// output: 8\n", "", 1)
		}
		err := mustParse(t, src).verify(io.Discard)
		if err == nil || !strings.Contains(err.Error(), k.want) {
			t.Errorf("%s: got error %v, want one containing %q", name, err, k.want)
		}
	}
}

// The output lines a test program looks for when a request changes the
// blanks of an example.
func TestExpectedLines(t *testing.T) {
	_, c := shipped(t)
	byName := map[string]int{}
	for i, ex := range c.examples {
		byName[ex.name] = i
	}
	for _, k := range []struct {
		name   string
		values []string
		want   []string
	}{
		{"addTwoNumbers", nil, []string{"3 + 4 = 7"}},
		{"countUp", nil, []string{"1", "10"}},
		{"countUp", []string{"", ""}, []string{"1", "10"}},
		{"countUp", []string{"1", "10"}, []string{"1", "10"}},      // its own values, written out
		{"countUp", []string{"5", "20"}, []string{"5", "20"}},      // both lines show a blank's value
		{"countUp", []string{"", "20"}, []string{"1", "20"}},       // one changed, one kept
		{"countUp", []string{"7", "7"}, []string{"7"}},             // two lines that became the same
		{"countDown", []string{"3", "8"}, []string{"8", "3"}},      // blanks are 1 and 10, lines are 10 and 1
		{"sumUpTo", []string{"5", "20"}, []string{"from 5 to 20"}}, // the total is worked out, so that line stays behind
		{"printTriangle", []string{"8"}, nil},                      // no line shows the 5
		{"sayHello", []string{`"Good day"`}, []string{"Good day"}},
		{"sayTextTimes", []string{`"Hi"`, "5"}, []string{"Hi"}}, // three lines became one
		{"sayTextTimes", []string{`"Hello"`, "3"}, []string{"Hello", "Hello", "Hello"}},
		{"sayTextCounted", []string{`"Lap"`, "2"}, []string{"2 Lap"}}, // only the last line shows the 3
		{"sayTextNumber", []string{`"Year:"`, "2026"}, []string{"Year: 2026"}},
		{"sayTextSum", []string{`"Total:"`, "12", "30"}, []string{"Total:"}},
		{"sayTextLargest", []string{`"Top:"`, "88", "92"}, []string{"Top:"}},
		{"askText", []string{`"Why \"so\"?"`}, []string{`Why "so"?`}},
	} {
		if got := c.expected(byName[k.name], k.values); !reflect.DeepEqual(got, k.want) && (len(got)+len(k.want) > 0) {
			t.Errorf("%s with %q: got %q, want %q", k.name, k.values, got, k.want)
		}
	}
}

func TestWriteTest(t *testing.T) {
	m, c := shipped(t)
	steps, err := plan(m, c, []string{"ask for the width and height and print the area", `say "Hi" 2 times`, "count to 20 from 5"}, io.Discard)
	if err != nil {
		t.Fatal(err)
	}
	test := c.writeTest(steps)
	for _, want := range []string{
		"package main\n\nimport (\n\t\"context\"\n",
		"\ttyped := []string{\n\t\t\"3\",\n\t\t\"4\",\n\t}\n",
		"\twant := []string{\n\t\t\"Area: 12\",\n\t\t\"Perimeter: 14\",\n\t\t\"Hi\",\n\t\t\"5\",\n\t\t\"20\",\n\t}\n",
		"\n// TestArea checks area with the examples from the training data.\nfunc TestArea(t *testing.T) {\n\tif got := area(3, 4); got != 12 {\n\t\tt.Errorf(\"area(3, 4) = %v, want 12\", got)\n\t}\n",
		"func TestPerimeter(t *testing.T) {",
	} {
		if !strings.Contains(test, want) {
			t.Errorf("the test program has no\n%s\nin\n%s", want, test)
		}
	}
	if strings.Contains(test, "TestAdd(") || strings.Index(test, "TestArea") > strings.Index(test, "TestPerimeter") {
		t.Error("the tests of the helpers: wrong ones or wrong order")
	}
	if got := c.testNames(steps); !reflect.DeepEqual(got, []string{"TestProgram", "TestArea", "TestPerimeter"}) {
		t.Errorf("testNames: %v", got)
	}
	if formatted, err := format.Source([]byte(test)); err != nil || string(formatted) != test {
		t.Errorf("the test program is not gofmt-clean: %v", err)
	}

	// Nothing to type and nothing known to be printed.
	steps, _ = plan(m, c, []string{"draw a triangle 8 rows tall"}, io.Discard)
	if test := c.writeTest(steps); !strings.Contains(test, "\ttyped := []string{}\n\t// No output line of the training data is known to hold for these values,\n\t// so this test only checks that the program runs to its end.\n\twant := []string{}\n") {
		t.Errorf("a test with nothing to look for:\n%s", test)
	}
	// Quotes, a backslash and a percent sign in a text and in a test line.
	steps, _ = plan(m, c, []string{`say "50% \ off"`, "what grade is my score"}, io.Discard)
	test = c.writeTest(steps)
	if !strings.Contains(test, "\t\t\"50% \\\\ off\",\n") {
		t.Errorf("awkward text in the test program:\n%s", test)
	}
	if !strings.Contains(test, "\tif got := letterGrade(95); got != \"A\" {\n\t\tt.Errorf(\"letterGrade(95) = %v, want \\\"A\\\"\", got)\n\t}\n") {
		t.Errorf("a test line with a text result:\n%s", test)
	}
	if formatted, err := format.Source([]byte(test)); err != nil || string(formatted) != test {
		t.Errorf("the test program is not gofmt-clean: %v", err)
	}

	// The test data survives saving and loading.
	path := filepath.Join(t.TempDir(), "model.gguf")
	if err := os.WriteFile(path, encode(m, c), 0o644); err != nil {
		t.Fatal(err)
	}
	m2, c2, err := readModel(path)
	if err != nil || c2.noTests {
		t.Fatalf("reading the model back: %v", err)
	}
	for _, requests := range [][]string{{"ask for the width and height and print the area", `say "Hi" 2 times`, "count to 20 from 5"}, {"what grade is my score"}, {`ask "Name?" then print "Sum:" 2 plus 3`}} {
		before, _ := plan(m, c, requests, io.Discard)
		after, err := plan(m2, c2, requests, io.Discard)
		if err != nil || c2.writeTest(after) != c.writeTest(before) || c2.write(after) != c.write(before) {
			t.Errorf("%q: the program or its test changed after saving and loading (%v)", requests, err)
		}
	}
}

// The test programs really run: with the program they belong to, in a
// folder of their own, the way run saves them.
func TestGeneratedTestsRun(t *testing.T) {
	if testing.Short() {
		t.Skip("runs the go command several times")
	}
	m, c := shipped(t)
	run := func(requests ...string) (string, error) {
		steps, err := plan(m, c, requests, io.Discard)
		if err != nil {
			t.Fatal(err)
		}
		dir := t.TempDir()
		for name, text := range map[string]string{"main.go": c.write(steps), "main_test.go": c.writeTest(steps), "go.mod": "module generated\n\ngo 1.21\n"} {
			if err := os.WriteFile(filepath.Join(dir, name), []byte(text), 0o644); err != nil {
				t.Fatal(err)
			}
		}
		cmd := exec.Command("go", "test", "-count=1", "-v", ".")
		cmd.Dir = dir
		cmd.Env = append(os.Environ(), "GOFLAGS=", "GOWORK=off")
		out, err := cmd.CombinedOutput()
		return string(out), err
	}
	// A stored function that reads input, a function with a blank, new code
	// that calls a tested helper, all in one program.
	out, err := run("ask for the width and height and print the area", "count down from 5", `ask "Name?" then say "Hi," with the answer 2 times and print "Sum:" 12 plus 30`)
	if err != nil || !strings.Contains(out, "--- PASS: TestProgram") || !strings.Contains(out, "--- PASS: TestArea") || !strings.Contains(out, "--- PASS: TestAdd") {
		t.Errorf("a good program failed its own tests: %v\n%s", err, out)
	}
	// Counting up from 10 to 1 prints nothing. The test program notices.
	out, err = run("count from 10 to 1")
	if err == nil || !strings.Contains(out, `the program should print "10", but it printed:`) {
		t.Errorf("a program that prints nothing passed: %v\n%s", err, out)
	}
}

// Every template in TEMPLATES.md is real: added to the shipped examples,
// the templates parse, compile, run, pass their test lines, and their own
// test requests give what the page says.
func TestTemplates(t *testing.T) {
	page, err := os.ReadFile("TEMPLATES.md")
	if err != nil {
		t.Fatal(err)
	}
	source, err := os.ReadFile(filepath.FromSlash(examplesFile))
	if err != nil {
		t.Fatal(err)
	}
	const lookUp = "\n$ bash run.sh triggers "
	var code, requests, lookUps []string
	for i, part := range strings.Split(string(page), "```") {
		switch {
		case i%2 == 0: // outside a block
		case strings.HasPrefix(part, "go\n"):
			code = append(code, strings.TrimPrefix(part, "go\n"))
		case strings.HasPrefix(part, "text\n"):
			requests = append(requests, strings.Split(strings.TrimSpace(strings.TrimPrefix(part, "text\n")), "\n")...)
		case strings.HasPrefix(part, lookUp):
			lookUps = append(lookUps, strings.TrimPrefix(part, lookUp))
		}
	}
	if len(code) != 8 || len(requests) != 7 || len(lookUps) != 1 {
		t.Fatalf("found %d code blocks, %d test requests and %d look-ups in TEMPLATES.md", len(code), len(requests), len(lookUps))
	}
	c := mustParse(t, string(source)+"\n"+strings.Join(code, "\n"))
	if c.funcs != 29 || len(c.examples) != 52 {
		t.Errorf("with the templates: %d functions of %d examples", c.funcs, len(c.examples))
	}
	defer func(old time.Duration) { checkTimeout = old }(checkTimeout)
	checkTimeout = 10 * time.Second
	if err := c.verify(io.Discard); err != nil {
		t.Fatalf("the templates do not pass training's checks: %v", err)
	}
	lines, _ := readFamilies(filepath.FromSlash(familiesFile))
	m, data := prepare(c, lines)
	m.train(data)
	c.trainPieces()
	for i, ex := range c.examples {
		pick, own := m.choose, i
		if ex.piece {
			pick, own = c.choosePiece, i-c.funcs
		}
		for _, label := range ex.labels {
			if got, _, err := pick(label); err != nil || got != own {
				t.Errorf("with the templates added, the label %q of %s picks something else", label, ex.name)
			}
		}
	}
	for _, line := range requests {
		want, request, ok := strings.Cut(line, "\t")
		if !ok {
			t.Fatalf("a test request without a tab: %q", line)
		}
		got := c.written(m, request)
		if !strings.Contains(want, `"`) { // a function's name
			got = strings.TrimSuffix(strings.TrimPrefix(got, "(not new code: the stored function "), ")")
		}
		if got != want {
			t.Errorf("%s\n   got %s\n  want %s", request, got, want)
		}
	}
	// The look-up of trigger words on the page is what the program prints.
	for _, shown := range lookUps {
		ask, want, _ := strings.Cut(shown, "\n")
		var out bytes.Buffer
		lookUpTriggers(&out, m, c, strings.Fields(ask))
		if out.String() != want {
			t.Errorf("triggers %s prints\n%s\nand TEMPLATES.md shows\n%s", ask, out.String(), want)
		}
	}
	// What the page says is written, is written.
	for request, want := range map[string]string{
		`underline "Menu" with 4 dashes`:    "\tsayUnderlined(\"Menu\", 4)\n",
		`print "Pairs:" 6 doubled`:          "\tfmt.Println(\"Pairs:\", double(6))\n",
		`shout "Stop" then say "Thank you"`: "\tfmt.Println(strings.ToUpper(\"Stop\"))\n\tfmt.Println(\"Thank you\")\n",
		"print a line of 30 dashes":         "\tprintDashes()\n",
		`ask for the number "Side?" then say "Area of the square:" with the number squared`: "\ttypedNumber = askNumber(\"Side?\" + \" \")\n\tfmt.Println(\"Area of the square:\", square(typedNumber))\n",
	} {
		steps, err := plan(m, c, []string{request}, io.Discard)
		if err != nil || !strings.Contains(c.write(steps), "func main() {\n"+want+"}\n") {
			t.Errorf("%s: %v\n%s", request, err, c.write(steps))
		}
	}
	steps, _ := plan(m, c, []string{`print "Pairs:" 6 doubled`, "double a number"}, io.Discard)
	if test := c.writeTest(steps); !strings.Contains(test, "func TestDouble(t *testing.T) {\n\tif got := double(4); got != 8 {") || !strings.Contains(test, "\t\t\"Pairs:\",\n\t\t\"Twice 21 is 42\",\n") || !strings.Contains(test, "\t\t\"21\",\n") {
		t.Errorf("the test program for the templates:\n%s", test)
	}
	// New code that works with a typed number: the test types one, looks for
	// both texts, and brings the test of the helper.
	steps, _ = plan(m, c, []string{`ask for the number "Side?" then say "Area of the square:" with the number squared`}, io.Discard)
	if test := c.writeTest(steps); !strings.Contains(test, "\ttyped := []string{\n\t\t\"6\",\n\t}\n\twant := []string{\n\t\t\"Side?\",\n\t\t\"Area of the square:\",\n\t}\n") || !strings.Contains(test, "func TestSquare(t *testing.T) {") {
		t.Errorf("the test program for a typed number:\n%s", test)
	}
}

// Numbers in a label show where a request will carry its own. They do not
// vote among the functions, so a label needs a word besides them.
func TestNumbersDoNotVoteAmongFunctions(t *testing.T) {
	m, c := shipped(t)
	for _, number := range []string{"1", "10", "100", "5"} {
		if _, known := m.index[number]; known {
			t.Errorf("%s is a word of the chooser", number)
		}
	}
	if got := strings.Join(functionWords(`count from 1 to 10 and say "5 times"`), " "); got != "count say" {
		t.Errorf("functionWords: %q", got)
	}
	// The same request with other numbers picks the same function.
	for _, pair := range [][2]string{{"count from 1 to 10", "count from 37 to 512"}, {"sum of all the numbers from 1 to 100", "sum of all the numbers from 3 to 9"}} {
		a, _, _ := m.choose(pair[0])
		b, _, _ := m.choose(pair[1])
		if a != b {
			t.Errorf("%q picks %s, %q picks %s", pair[0], c.examples[a].name, pair[1], c.examples[b].name)
		}
	}
	bad := strings.Replace(sampleSource, "// label: print a greeting", "// label: 1 to 10", 1)
	if _, err := parseSource("functions.go", []byte(bad)); err == nil || !strings.Contains(err.Error(), "has no word that votes") {
		t.Errorf("a label of numbers and joining words only: %v", err)
	}
}
