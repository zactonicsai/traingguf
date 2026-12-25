package main

import (
	"bytes"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"unicode/utf8"
)

// Every word of the list, typed alone, must get what the list says.
func TestTriggerWordsLeadWhereTheListSays(t *testing.T) {
	m, c := shipped(t)

	groups := triggersOf(m)
	if len(groups) != c.funcs {
		t.Fatalf("%d groups for %d functions", len(groups), c.funcs)
	}
	listed := 0
	for answer, group := range groups {
		for i, tr := range group {
			listed++
			if i > 0 && group[i-1].percent < tr.percent {
				t.Errorf("%s: %s (%d%%) is listed after %s (%d%%)", c.examples[answer].name, tr.word, tr.percent, group[i-1].word, group[i-1].percent)
			}
			// The family name and every other spelling: one-word requests.
			for _, spelling := range append([]string{tr.word}, tr.also...) {
				var log bytes.Buffer
				steps, err := plan(m, c, []string{spelling}, &log)
				if err != nil {
					t.Errorf("%q: %v", spelling, err)
					continue
				}
				want := fmt.Sprintf("%q -> %s, %d%% match", spelling, c.examples[answer].name, tr.percent)
				if steps[0].ex != answer || !strings.HasPrefix(log.String(), want) {
					t.Errorf("the list says %s, the program says %s", want, strings.TrimSpace(log.String()))
				}
			}
		}
	}
	if listed != len(m.vocab) {
		t.Errorf("%d of %d word families are listed", listed, len(m.vocab))
	}

	v := c.pieceVote
	listed = 0
	for answer, group := range triggersOf(v) {
		piece := c.examples[c.funcs+answer]
		for _, tr := range group {
			listed++
			if _, isCount := isHowMany(tr.word); isCount {
				continue // never alone: see TestCountWordsInTheList
			}
			for _, spelling := range append([]string{tr.word}, tr.also...) {
				request := spelling + ` "Hi"`
				if !c.wantsNewCode(m, request) {
					t.Errorf("%s is not a request for new code", request)
					continue
				}
				steps, _, err := c.newCode(request)
				if err != nil || len(steps) != 1 {
					t.Errorf("%s: %v, %d steps", request, err, len(steps))
					continue
				}
				if got := c.examples[steps[0].ex]; got.name != piece.name {
					t.Errorf("%s: the list says %s, the program writes %s", request, piece.name, got.name)
				}
			}
		}
	}
	if listed != len(v.vocab) {
		t.Errorf("%d of %d word families of the pieces are listed", listed, len(v.vocab))
	}
}

// A word that only the functions know hands a request with a text in quotes
// to the functions, as the list says. The numbers two to ten written as
// words are the exception the list names: next to a text they are numbers.
func TestFunctionWordsKeepARequestWithTheFunctions(t *testing.T) {
	m, c := shipped(t)
	only, numbers := 0, 0
	for spelling := range m.index {
		if _, ofPieces := c.pieceVote.index[spelling]; ofPieces {
			continue
		}
		request := `say "Hi" ` + spelling
		if _, isNumber := spelled[spelling]; isNumber {
			numbers++
			if !c.wantsNewCode(m, request) {
				t.Errorf("%s is not written as new code, though %q is a number there", request, spelling)
			}
			continue
		}
		only++
		if c.wantsNewCode(m, request) {
			t.Errorf("%s is written as new code, though only the functions know %q", request, spelling)
		}
	}
	if only == 0 || numbers == 0 {
		t.Errorf("%d words that only the functions know, %d of them spelled numbers", only, numbers)
	}
}

func TestCountWordsInTheList(t *testing.T) {
	m, c := shipped(t)
	var out bytes.Buffer
	listTriggers(&out, m, c)
	text := out.String()

	// A count word is printed as what it stands for, under the piece it
	// leans to, and it is not counted among the trigger words.
	v := c.pieceVote
	counts := 0
	for id, name := range v.vocab {
		count, isCount := isHowMany(name)
		if !isCount {
			continue
		}
		counts++
		answer, percent := v.alone(id)
		row := fmt.Sprintf("  %-14s %3d%%\n", "("+numbersWord(count)+")", percent)
		heading := "\n" + c.examples[c.funcs+answer].name + ": "
		at := strings.LastIndex(text[:strings.Index(text, row)+1], "\n\n")
		if !strings.Contains(text, row) || !strings.HasPrefix(text[at+1:], heading) {
			t.Errorf("%s: no row %q under %q", name, row, heading)
		}
	}
	if counts == 0 || strings.Contains(text, "#") {
		t.Errorf("%d count words, and the list shows a # somewhere", counts)
	}
	want := fmt.Sprintf("\n%d trigger words in %d spellings, for %d pieces.\n", len(v.vocab)-counts, len(v.index)-counts, len(c.examples)-c.funcs)
	if !strings.Contains(text, want) {
		t.Errorf("missing %q", want)
	}
	want = fmt.Sprintf("\n%d trigger words in %d spellings, for %d functions.\n", len(m.vocab), len(m.index), c.funcs)
	if !strings.Contains(text, want) {
		t.Errorf("missing %q", want)
	}

	// With a word, the count votes too: one number turns "say" from one
	// line of text into a text followed by that number.
	for request, piece := range map[string]string{`say "Hi"`: "sayText", `say "Hi" 5`: "sayTextNumber"} {
		steps, _, err := c.newCode(request)
		if err != nil || c.examples[steps[0].ex].name != piece {
			t.Errorf("%s: %v, want %s", request, err, piece)
		}
	}
	// Numbers without a word are no request for new code.
	if c.wantsNewCode(m, `"Hi" 5`) {
		t.Error(`"Hi" 5 is a request for new code`)
	}
}

func TestTriggerListLayout(t *testing.T) {
	m, c := shipped(t)
	var out bytes.Buffer
	listTriggers(&out, m, c)
	text := out.String()
	for i, line := range strings.Split(text, "\n") {
		if utf8.RuneCountInString(line) > lineWidth || strings.TrimRight(line, " ") != line {
			t.Errorf("line %d is too long or ends in a space: %q", i+1, line)
		}
	}
	// Every function and piece has a heading that says what it does.
	for _, ex := range c.examples {
		does := about(c.decls[ex.decl], ex.name)
		if does == "" || !strings.Contains(text, "\n\n"+wrapped("", ex.name+": "+does)+"\n") {
			t.Errorf("%s: no heading with %q", ex.name, does)
		}
	}
	for _, want := range []string{
		"Trigger words: every word the model reacts to, and what it leads to.\n",
		"\nsayHello: prints a greeting\n  hello           99%  helloed helloes helloing hi\n",
		"\nNo trigger: a an the of to and for in on it is me my i that this with at by\n            from as be are then\n",
		"\nsayTextSum: prints a text and the sum of two numbers from the request\n",
		"  (no single word leads here. The surest pair: answer + multiply, ",
	} {
		if !strings.Contains(text, want) {
			t.Errorf("the list does not have %q", want)
		}
	}
	// Without pieces there is no second list.
	plain := *c
	plain.pieceVote = nil
	out.Reset()
	listTriggers(&out, m, &plain)
	if got := out.String(); strings.Contains(got, "New code") || !strings.HasSuffix(got, neverVote) {
		t.Errorf("a model without pieces ends with %q", got[max(0, len(got)-200):])
	}
}

// The surest pair, typed as a request, gets the answer it is listed under.
func TestSurestPair(t *testing.T) {
	m, c := shipped(t)
	v := c.pieceVote
	pairs := 0
	for answer, group := range triggersOf(v) {
		if len(group) > 0 {
			continue
		}
		a, b, percent, found := surestPair(v, answer)
		if !found {
			t.Errorf("%s: no pair", c.examples[c.funcs+answer].name)
			continue
		}
		pairs++
		request := v.vocab[a] + " " + v.vocab[b] + ` "Hi"`
		steps, _, err := c.newCode(request)
		if err != nil || steps[0].ex != c.funcs+answer || percent < 50 {
			t.Errorf("%s (%d%%): %v, want %s", request, percent, err, c.examples[c.funcs+answer].name)
		}
	}
	if pairs == 0 {
		t.Error("the shipped pieces have no piece without a single trigger word: the pair line is untested")
	}
	for answer, group := range triggersOf(m) {
		if len(group) == 0 {
			t.Errorf("%s has no trigger word of its own", c.examples[answer].name)
		}
	}

	// Three answers and two words. Each word alone picks its own answer,
	// and only both together pick the third.
	small := newMatcher(3, []string{"left", "right"})
	copy(small.weights, []float32{2, 0, 0, 2, 1.5, 1.5})
	groups := triggersOf(small)
	if len(groups[0]) != 1 || len(groups[1]) != 1 || len(groups[2]) != 0 {
		t.Fatalf("groups: %+v", groups)
	}
	if a, b, percent, found := surestPair(small, 2); !found || a != 0 || b != 1 || percent < 34 || percent > 50 {
		t.Errorf("pair for the third answer: %d %d %d%% %v", a, b, percent, found)
	}
	var out bytes.Buffer
	writeGroup(&out, small, 2, "both", "needs two words", groups[2])
	if !strings.Contains(out.String(), "both: needs two words\n  (no single word leads here. The surest pair: left + right, ") {
		t.Errorf("pair line: %q", out.String())
	}
	// Take the third answer's points away and nothing leads to it.
	copy(small.weights, []float32{2, 0, 0, 2, -1, -1})
	out.Reset()
	writeGroup(&out, small, 2, "never", "", triggersOf(small)[2])
	if out.String() != "\nnever\n  (no single word and no pair of words leads here)\n" {
		t.Errorf("no pair: %q", out.String())
	}
}

func TestAbout(t *testing.T) {
	for _, test := range []struct{ decl, name, want string }{
		{"// sayHello prints a greeting.\nfunc sayHello() {", "sayHello", "prints a greeting"},
		{"// countUp prints the whole numbers from a first number up to a last\n// number, one per line.\nfunc countUp() {", "countUp", "prints the whole numbers from a first number up to a last number, one per line"},
		{"// sayTextTimes prints a text a number of times. Its line is a call with two\n// inputs, and both come from the request.\nfunc sayTextTimes() {", "sayTextTimes", "prints a text a number of times"},
		{"// area gives the area.\n//\n// More about it. And more.\nfunc area() {", "area", "gives the area"},
		{"// Prints a greeting\nfunc hi() {", "hi", "Prints a greeting"},
		{"func bare() {", "bare", ""},
	} {
		if got := about(test.decl, test.name); got != test.want {
			t.Errorf("about(%q) = %q, want %q", test.decl, got, test.want)
		}
	}
}

func TestWrapped(t *testing.T) {
	long := strings.Repeat("word ", 40)
	got := wrapped("  start  ", long)
	lines := strings.Split(got, "\n")
	if len(lines) != 3 || !strings.HasPrefix(lines[0], "  start  word word") {
		t.Fatalf("wrapped: %q", got)
	}
	for i, line := range lines {
		if len(line) > lineWidth || strings.HasSuffix(line, " ") || (i > 0 && !strings.HasPrefix(line, "         word")) {
			t.Errorf("line %d: %q", i, line)
		}
	}
	if strings.Join(strings.Fields(got), " ") != "start "+strings.TrimSpace(long) {
		t.Error("wrapped lost or added words")
	}
	if got := wrapped("  word            99%  ", ""); got != "  word            99%" {
		t.Errorf("nothing to wrap: %q", got)
	}
	if got := wrapped("", "one"); got != "one" {
		t.Errorf("one word: %q", got)
	}
}

func TestLookUpTriggers(t *testing.T) {
	m, c := shipped(t)
	percent := func(vote *matcher, w string) string {
		_, p := vote.alone(vote.index[w])
		return fmt.Sprintf(" %d%%", p)
	}
	v := c.pieceVote
	var out bytes.Buffer
	lookUpTriggers(&out, m, c, []string{"Hello adds", "minus the 7 banana two five", "what's"})
	want := strings.Join([]string{
		"word           function                  new code",
		"hello          sayHello" + fmt.Sprintf("%-18s", percent(m, "hello")) + "-",
		"adds           addTwoNumbers" + fmt.Sprintf("%-13s", percent(m, "adds")) + "sayTextSum" + percent(v, "adds"),
		"minus          -                         sayTextDifference" + percent(v, "minus"),
		"the            (a joining word: it never votes)",
		"7              (a number: it fills a blank, and next to a text the numbers are counted)",
		"banana         (not a word the model knows)",
		"two            addTwoNumbers" + fmt.Sprintf("%-13s", percent(m, "two")) + "(read as the number 2)",
		"five           -                         (read as the number 5)",
		"what           showDateAndTime" + fmt.Sprintf("%-11s", percent(m, "what")) + "sayAnswer" + percent(v, "what"),
		"'              showDateAndTime" + fmt.Sprintf("%-11s", percent(m, "'")) + "askText" + percent(v, "'"),
		"s              showDateAndTime" + fmt.Sprintf("%-11s", percent(m, "s")) + "askText" + percent(v, "s"),
	}, "\n") + "\n"
	if out.String() != want {
		t.Errorf("look-up:\n%s\nwant:\n%s", out.String(), want)
	}

	// A whole request: its words in order, and the text in quotes as a text.
	out.Reset()
	lookUpTriggers(&out, m, c, []string{`say "Hi there" 3 times`, `an "open quote`})
	want = strings.Join([]string{
		"word           function                  new code",
		"say            sayHello" + fmt.Sprintf("%-18s", percent(m, "say")) + "sayText" + percent(v, "say"),
		`"Hi there"     (a text in quotes: it fills a blank and never votes)`,
		"3              (a number: it fills a blank, and next to a text the numbers are counted)",
		"times          printTimesTable" + fmt.Sprintf("%-11s", percent(m, "times")) + "sayTextTimes" + percent(v, "times"),
		"an             (a joining word: it never votes)",
		`"              (not a word the model knows)`,
		"open           (not a word the model knows)",
		"quote          (not a word the model knows)",
	}, "\n") + "\n"
	if out.String() != want {
		t.Errorf("look-up of a request:\n%s\nwant:\n%s", out.String(), want)
	}

	// A model without pieces has one column.
	plain := *c
	plain.pieceVote = nil
	out.Reset()
	lookUpTriggers(&out, m, &plain, []string{"hello minus 7 five"})
	want = "word           function\n" +
		"hello          sayHello" + percent(m, "hello") + "\n" +
		"minus          (not a word the model knows)\n" +
		"7              (a number: it fills a blank)\n" +
		"five           (not a word the model knows)\n"
	if out.String() != want {
		t.Errorf("look-up without pieces:\n%s\nwant:\n%s", out.String(), want)
	}
}

// The command reads the model file, and leaves it as it was.
func TestRunTriggers(t *testing.T) {
	m, c := shipped(t)
	path := filepath.Join(t.TempDir(), "model.gguf")
	saved := encode(m, c)
	if err := os.WriteFile(path, saved, 0o644); err != nil {
		t.Fatal(err)
	}
	var out bytes.Buffer
	if err := runTriggers(path, nil, &out); err != nil {
		t.Fatal(err)
	}
	for _, ex := range c.examples {
		if heading := "\n\n" + wrapped("", ex.name+": "+about(c.decls[ex.decl], ex.name)) + "\n"; !strings.Contains(out.String(), heading) {
			t.Errorf("the list from the model file has no %q", heading)
		}
	}
	// The same words under the same answers as before saving.
	m2, c2, err := readModel(path)
	if err != nil {
		t.Fatal(err)
	}
	for _, votes := range [][2]*matcher{{m, m2}, {c.pieceVote, c2.pieceVote}} {
		for id, name := range votes[0].vocab {
			before, percent := votes[0].alone(id)
			after, percent2 := votes[1].alone(votes[1].index[name])
			if before != after || percent-percent2 > 1 || percent2-percent > 1 {
				t.Errorf("%s: answer %d at %d%% before saving, answer %d at %d%% after", name, before, percent, after, percent2)
			}
		}
	}
	out.Reset()
	if err := runTriggers(path, []string{"hello"}, &out); err != nil || !strings.Contains(out.String(), "\nhello          sayHello ") {
		t.Errorf("look-up from the model file: %v, %q", err, out.String())
	}
	if after, err := os.ReadFile(path); err != nil || !bytes.Equal(after, saved) {
		t.Errorf("the model file changed: %v", err)
	}
	if err := runTriggers(filepath.Join(t.TempDir(), "none.gguf"), nil, io.Discard); err == nil {
		t.Error("no error for a missing model file")
	}
}
