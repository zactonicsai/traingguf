package main

// Trigger words.
//
// "triggers" lists every word the model reacts to and what that word leads
// to. Among the functions that is the function a request gets when the word
// is its only known word. In new code it is the piece a text in quotes gets
// when the word stands alone next to it.
//
// The list is a reading aid for writing requests and labels. In a request
// with several known words all of them vote, so one word can be outvoted.

import (
	"fmt"
	"io"
	"sort"
	"strconv"
	"strings"
	"unicode/utf8"
)

// lineWidth is how wide the lists are printed.
const lineWidth = 78

// trigger is one word family and how strongly it points to its answer.
type trigger struct {
	word    string   // the name of the family
	also    []string // its other spellings
	percent int      // how sure the vote is with this word alone
}

// alone returns the answer a word family picks when it is the only known
// word of a request, and how sure the vote then is. It is the percentage
// "write" prints as the match for a request of that one word.
func (m *matcher) alone(id int) (answer, percent int) {
	p := m.probs([]int{id})
	answer = best(p)
	return answer, wholePercent(p[answer])
}

// wholePercent rounds a share of 1 to a whole percentage, as %.0f does.
func wholePercent(share float64) int {
	percent, _ := strconv.Atoi(strconv.FormatFloat(100*share, 'f', 0, 64))
	return percent
}

// triggersOf sorts the word families of a vote by the answer each one picks
// on its own. It returns one list per answer, the surest word first.
func triggersOf(m *matcher) [][]trigger {
	members := make([][]string, len(m.vocab))
	for _, spelling := range m.spellings() {
		id := m.index[spelling]
		members[id] = append(members[id], spelling)
	}
	groups := make([][]trigger, m.classes)
	for id, name := range m.vocab {
		answer, percent := m.alone(id)
		groups[answer] = append(groups[answer], trigger{name, members[id], percent})
	}
	for _, group := range groups {
		sort.SliceStable(group, func(a, b int) bool {
			if group[a].percent != group[b].percent {
				return group[a].percent > group[b].percent
			}
			return group[a].word < group[b].word
		})
	}
	return groups
}

// surestPair finds the two word families that together are surest of an
// answer. It is for an answer that no single word leads to.
func surestPair(m *matcher, answer int) (first, second, percent int, found bool) {
	surest := 0.0
	for a := range m.vocab {
		for b := a + 1; b < len(m.vocab); b++ {
			if p := m.probs([]int{a, b}); best(p) == answer && p[answer] > surest {
				first, second, surest, found = a, b, p[answer], true
			}
		}
	}
	return first, second, wholePercent(surest), found
}

// about says what an example does, in the words of its comment: for
// "// countUp prints the numbers." above countUp it returns "prints the
// numbers". Only the first sentence is used.
func about(decl, name string) string {
	var said []string
	for _, line := range strings.Split(decl, "\n") {
		text := strings.TrimSpace(strings.TrimPrefix(line, "//"))
		if !strings.HasPrefix(line, "//") || text == "" {
			break
		}
		said = append(said, strings.Fields(text)...)
	}
	text := strings.TrimPrefix(strings.Join(said, " "), name+" ")
	if end := strings.Index(text, ". "); end >= 0 {
		text = text[:end]
	}
	return strings.TrimSuffix(text, ".")
}

// wrapped breaks a text into lines of at most lineWidth characters. start
// is put in front of the first line, and the later lines are moved in to
// line up with the text of the first.
func wrapped(start, text string) string {
	indent := strings.Repeat(" ", utf8.RuneCountInString(start))
	line, out := start, ""
	for i, w := range strings.Fields(text) {
		switch {
		case i == 0:
			line += w
		case utf8.RuneCountInString(line)+1+utf8.RuneCountInString(w) > lineWidth:
			out += line + "\n"
			line = indent + w
		default:
			line += " " + w
		}
	}
	return strings.TrimRight(out+line, " ")
}

// numbersWord names a count word of the pieces: "1 number" for the word
// that stands for one number next to a text.
func numbersWord(count int) string {
	if count == 1 {
		return "1 number"
	}
	return strconv.Itoa(count) + " numbers"
}

// shown is a word as the lists print it. A count word of the pieces is
// printed as what it stands for.
func shown(word string, inRow bool) string {
	count, isCount := isHowMany(word)
	switch {
	case !isCount:
		return word
	case inRow:
		return "(" + numbersWord(count) + ")"
	}
	return numbersWord(count)
}

const triggersIntro = `Trigger words: every word the model reacts to, and what it leads to.

Functions. A request with one of these words alone gets the function the
word is listed under. The percentage says how sure the model is with that
word alone. In a longer request every known word votes, so a word can be
outvoted by the others.
`

const neverVote = `These joining words never vote. A number does not vote either: it fills a
blank. A punctuation mark or a symbol is a word of its own.
`

const piecesIntro = `
New code. A request with a text in double quotes is written line by line
from pieces. A word that stands alone next to the text gets the piece it is
listed under. Use words of this second list around the text: a word that is
only in the first list hands the whole request to the functions.
`

const countsNote = `
(1 number), (2 numbers) and so on: how many numbers stand next to the text
votes like a word. Which numbers they are does not matter to the vote. The
numbers two to ten can be written as words there, and count as numbers.
`

// writeGroup prints one answer with the words that lead to it.
func writeGroup(out io.Writer, m *matcher, answer int, name, does string, group []trigger) {
	if does != "" {
		name += ": " + does
	}
	fmt.Fprintf(out, "\n%s\n", wrapped("", name))
	for _, t := range group {
		start := fmt.Sprintf("  %-14s %3d%%  ", shown(t.word, true), t.percent)
		fmt.Fprintln(out, wrapped(start, strings.Join(t.also, " ")))
	}
	if len(group) > 0 {
		return
	}
	if a, b, percent, found := surestPair(m, answer); found {
		fmt.Fprintf(out, "  (no single word leads here. The surest pair: %s + %s, %d%%)\n",
			shown(m.vocab[a], false), shown(m.vocab[b], false), percent)
	} else {
		fmt.Fprintln(out, "  (no single word and no pair of words leads here)")
	}
}

// listTriggers prints every trigger word of a model under what it leads
// to: first the functions, then the pieces of new code.
func listTriggers(out io.Writer, m *matcher, c *code) {
	fmt.Fprint(out, triggersIntro)
	for answer, group := range triggersOf(m) {
		ex := c.examples[answer]
		writeGroup(out, m, answer, ex.name, about(c.decls[ex.decl], ex.name), group)
	}
	fmt.Fprintf(out, "\n%d trigger words in %d spellings, for %d functions.\n", len(m.vocab), len(m.index), c.funcs)
	fmt.Fprintf(out, "\n%s\n%s", wrapped("No trigger: ", joiningList), neverVote)

	v := c.pieceVote
	if v == nil {
		return
	}
	fmt.Fprint(out, piecesIntro)
	counts := 0
	for _, name := range v.vocab {
		if _, isCount := isHowMany(name); isCount {
			counts++
		}
	}
	for answer, group := range triggersOf(v) {
		ex := c.examples[c.funcs+answer]
		writeGroup(out, v, answer, ex.name, about(c.decls[ex.decl], ex.name), group)
	}
	fmt.Fprintf(out, "\n%d trigger words in %d spellings, for %d pieces.\n", len(v.vocab)-counts, len(v.index)-counts, len(c.examples)-c.funcs)
	if counts > 0 {
		fmt.Fprint(out, countsNote)
	}
}

// lookUpTriggers says what each word of the given words or requests leads
// to on its own: among the functions, and in new code.
func lookUpTriggers(out io.Writer, m *matcher, c *code, ask []string) {
	v := c.pieceVote
	row := func(word, function, newCode string) {
		if v == nil {
			newCode = ""
		}
		fmt.Fprintln(out, strings.TrimRight(fmt.Sprintf("%-14s %-25s %s", word, function, newCode), " "))
	}
	leads := func(vote *matcher, first int, w string) string {
		id, known := vote.index[w]
		if !known {
			return "-"
		}
		answer, percent := vote.alone(id)
		return fmt.Sprintf("%s %d%%", c.examples[first+answer].name, percent)
	}
	word := func(w string) {
		_, isNumber := wholeNumber(w)
		switch {
		case joiningWords[w]:
			row(w, "(a joining word: it never votes)", "")
		case isNumber && v != nil:
			row(w, "(a number: it fills a blank, and next to a text the numbers are counted)", "")
		case isNumber:
			row(w, "(a number: it fills a blank)", "")
		default:
			function, newCode := leads(m, 0, w), "-"
			if digits, isSpelled := spelled[w]; isSpelled {
				newCode = "(read as the number " + digits + ")"
			} else if v != nil {
				newCode = leads(v, c.funcs, w)
			}
			if function == "-" && (newCode == "-" || v == nil) {
				function, newCode = "(not a word the model knows)", ""
			}
			row(w, function, newCode)
		}
	}
	row("word", "function", "new code")
	for _, request := range ask {
		texts, gaps := textsIn(request)
		for i, gap := range gaps {
			for _, w := range words(gap) {
				word(w)
			}
			if i < len(texts) {
				row(quote(texts[i]), "(a text in quotes: it fills a blank and never votes)", "")
			}
		}
	}
}

// runTriggers prints the trigger words of a model: all of them, or what
// the given words lead to.
func runTriggers(modelPath string, ask []string, out io.Writer) error {
	m, c, err := readModel(modelPath)
	if err != nil {
		return err
	}
	if len(ask) == 0 {
		listTriggers(out, m, c)
	} else {
		lookUpTriggers(out, m, c, ask)
	}
	return nil
}
