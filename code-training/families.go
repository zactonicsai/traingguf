package main

// Word families: spellings that count as the same word.
//
// Without them the model knows "count" but not "counts" or "counting". The
// trainer builds families from two things:
//
//   - Word forms. Every word in a label also gets its regular -s, -ed and
//     -ing spellings: count, counts, counted, counting.
//   - The families file. Each line lists words that mean the same, such as
//     "reverse flip backwards". A line with one word keeps that word on its
//     own, for the times the spelling rules link two words that only look
//     alike.
//
// Every spelling in a family shares one row of points. Each spelling becomes
// a token in the model file, so Ollama and llama.cpp know the same words.

import (
	"bufio"
	"fmt"
	"os"
	"sort"
	"strconv"
	"strings"
)

const familiesFile = "examples/families.txt"

// Joining words never vote. They stand in the labels of most functions, so
// their votes say little about which function is wanted, and now and then
// they outvote the word that matters, as the "a" did in "a calculator that
// adds".
const joiningList = `a an the of to and for in on it is me my i that
	this with at by from as be are then`

var joiningWords = wordSet(joiningList)

// Other small words vote like any word but get no forms: "what" must not
// grow into "whats", "whated" and "whating".
var plainWords = wordSet(`you your was were have has had not but all any can
	its their them they than what when where which who why how into out off
	over under until each every some more most will would could should there
	here also just only one two three four five six seven eight nine ten`)

func wordSet(list string) map[string]bool {
	set := map[string]bool{}
	for _, w := range strings.Fields(list) {
		set[w] = true
	}
	return set
}

// isVowel reports whether letter i of a word is a vowel. The u of "qu"
// is not: quit doubles its t like any short word (quitting).
func isVowel(w string, i int) bool {
	return strings.IndexByte("aeiou", w[i]) >= 0 && !(w[i] == 'u' && i > 0 && w[i-1] == 'q')
}

// voteWords returns the words of a text that take part in a vote: all of
// them except the joining words.
func voteWords(text string) []string {
	var out []string
	for _, w := range words(text) {
		if !joiningWords[w] {
			out = append(out, w)
		}
	}
	return out
}

// labelWords returns the words of a label that vote. Text in quotes only
// shows where a request will carry its own text, so it is left out.
func labelWords(label string) []string {
	_, rest := quotedIn(label)
	return voteWords(rest)
}

// functionWords returns the words of a label that vote among the functions:
// the voting words outside the quotes, without the numbers. A number in a
// label shows where a request will carry its own, so it is no sign of what
// is asked for: "count from 1 to 10" must not make every request with a 10
// in it look like counting.
func functionWords(label string) []string {
	var out []string
	for _, w := range labelWords(label) {
		if _, isNumber := wholeNumber(w); !isNumber {
			out = append(out, w)
		}
	}
	return out
}

// howMany is the word that stands for the numbers next to a text in the
// vote among the pieces. That vote does not see which numbers they are. It
// sees how many there are: "3 times" and "50 times" are the same words, and
// "2 plus 3" has two numbers where "3 times" has one. So a label with the
// piece's own numbers in it teaches the piece for all numbers, and a piece
// that takes two numbers is not taken for one that takes one.
func howMany(count int) string {
	return "#" + strconv.Itoa(count)
}

// isHowMany reports whether a word of the vote among the pieces is one made
// by howMany, and for how many numbers.
func isHowMany(word string) (int, bool) {
	if !strings.HasPrefix(word, "#") {
		return 0, false
	}
	return wholeNumber(word[1:])
}

// pieceWords returns the words of a label that vote among the pieces: the
// voting words outside the quotes, with the numbers counted.
func pieceWords(label string) []string {
	return countNumbers(labelWords(label))
}

// countNumbers returns the words without the numbers, and at the end the
// word that says how many numbers there were.
func countNumbers(ws []string) []string {
	out := make([]string, 0, len(ws)+1)
	count := 0
	for _, w := range ws {
		if _, isNumber := wholeNumber(w); isNumber {
			count++
		} else {
			out = append(out, w)
		}
	}
	if count > 0 {
		out = append(out, howMany(count))
	}
	return out
}

// numbersIn returns the numbers among the words, as they are written.
func numbersIn(ws []string) []string {
	var out []string
	for _, w := range ws {
		if _, isNumber := wholeNumber(w); isNumber {
			out = append(out, w)
		}
	}
	return out
}

// numbersNextToText says in words what a howMany word stands for.
func numbersNextToText(count int) string {
	if count == 1 {
		return "one number next to a text"
	}
	return strconv.Itoa(count) + " numbers next to a text"
}

// forms returns the regular -s, -ed and -ing spellings of a word, by the
// spelling rules taught in school. A word that already has one of those
// endings gets nothing more, apart from the plural of an -ing word
// (string, strings). Short words, the small words listed above and anything
// that is not plain letters get no forms.
func forms(w string) []string {
	n := len(w)
	if n < 3 || joiningWords[w] || plainWords[w] {
		return nil
	}
	for i := 0; i < n; i++ {
		if w[i] < 'a' || w[i] > 'z' {
			return nil
		}
	}
	ends := func(suffix string) bool { return strings.HasSuffix(w, suffix) }
	switch {
	case ends("ing"):
		return []string{w + "s"}
	case ends("ed") && !ends("eed"), ends("s") && !ends("ss"):
		return nil // already a form: typed, numbers
	}

	last, cut := w[n-1], w[:n-1]
	s, ed, ing := w+"s", w+"ed", w+"ing"
	switch {
	case last == 'y' && !isVowel(w, n-2): // copy: copies, copied
		s, ed = cut+"ies", cut+"ied"
	case last == 'e' && w[n-2] == 'e': // agree: agreed, agreeing
		ed = w + "d"
	case last == 'e': // reverse: reversed, reversing
		ed, ing = w+"d", cut+"ing"
	case last == 's' || last == 'x' || last == 'z' || last == 'o' || ends("ch") || ends("sh"): // guess: guesses
		s = w + "es"
	case doublesLast(w): // flip: flipped, flipping
		ed, ing = w+string(last)+"ed", w+string(last)+"ing"
	}
	return []string{s, ed, ing}
}

// doublesLast reports whether a word doubles its last letter before -ed and
// -ing: a word of one beat that ends consonant, vowel, consonant, such as
// flip, stop and sum.
func doublesLast(w string) bool {
	n := len(w)
	if isVowel(w, n-1) || !isVowel(w, n-2) || isVowel(w, n-3) || strings.IndexByte("wxy", w[n-1]) >= 0 {
		return false
	}
	beats := 0
	for i := 0; i < n; i++ {
		if isVowel(w, i) && (i == 0 || !isVowel(w, i-1)) {
			beats++
		}
	}
	return beats == 1
}

// readFamilies reads the families file: one family per line, words separated
// by spaces, with # starting a comment. A missing file means no families.
func readFamilies(path string) ([][]string, error) {
	f, err := os.Open(path)
	if os.IsNotExist(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	defer f.Close()
	var lines [][]string
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		lines = append(lines, strings.Fields(sc.Text()))
	}
	if err := sc.Err(); err != nil {
		return nil, err
	}
	return checkFamilies(path, lines)
}

// checkFamilies drops comments and blank lines and makes sure every entry
// is one word that is listed once.
func checkFamilies(name string, raw [][]string) ([][]string, error) {
	var lines [][]string
	seenAt := map[string]int{}
	for n, fields := range raw {
		var line []string
		for i, field := range fields {
			if i == 0 {
				field = strings.TrimPrefix(field, "\ufeff")
			}
			if strings.HasPrefix(field, "#") {
				break
			}
			ws := words(field)
			if len(ws) != 1 {
				return nil, fmt.Errorf("%s line %d: %q is not a single word", name, n+1, field)
			}
			if at, used := seenAt[ws[0]]; used {
				return nil, fmt.Errorf("%s line %d: %q is already on line %d; a word can be in one family only", name, n+1, ws[0], at)
			}
			seenAt[ws[0]] = n + 1
			line = append(line, ws[0])
		}
		if len(line) > 0 {
			lines = append(lines, line)
		}
	}
	return lines, nil
}

// buildFamilies gives every spelling the model will know the name of its
// family. Words from the families file come first and are never moved;
// then label words that are forms of each other are joined; then the forms
// nobody wrote are added.
func buildFamilies(lines [][]string, labelWords []string) map[string]string {
	family := map[string]string{}
	fixed := map[string]bool{} // placed by the families file
	alone := map[string]bool{} // kept on its own by the families file
	var written []string
	for _, line := range lines {
		for _, w := range line {
			family[w], fixed[w] = line[0], true
			written = append(written, w)
		}
		alone[line[0]] = len(line) == 1
	}
	for _, w := range labelWords {
		if _, ok := family[w]; !ok {
			family[w] = w
			written = append(written, w)
		}
	}

	// Join written words that are forms of each other: add, adds, adding.
	for _, w := range written {
		if alone[w] {
			continue
		}
		for _, form := range forms(w) {
			keep, gone := family[w], family[form]
			if gone == "" || fixed[form] || gone == keep || (fixed[keep] && fixed[gone]) {
				continue
			}
			if fixed[gone] { // a family from the file keeps its name
				keep, gone = gone, keep
			}
			for spelling, name := range family {
				if name == gone {
					family[spelling] = keep
				}
			}
		}
	}

	// Add the forms nobody wrote. The first family to make a form keeps it.
	for _, w := range written {
		if alone[w] {
			continue
		}
		for _, form := range forms(w) {
			if _, ok := family[form]; !ok {
				family[form] = family[w]
			}
		}
	}
	return family
}

// useFamilies teaches a matcher every spelling of the families it has.
func (m *matcher) useFamilies(family map[string]string) {
	for spelling, name := range family {
		if id, ok := m.index[name]; ok {
			m.index[spelling] = id
		}
	}
}

// spellings returns the known spellings that are not family names, in
// alphabetical order.
func (m *matcher) spellings() []string {
	var out []string
	for spelling, id := range m.index {
		if spelling != m.vocab[id] {
			out = append(out, spelling)
		}
	}
	sort.Strings(out)
	return out
}

// runWords prints the families in a model: all of them, or the ones the
// given words belong to. For a looked-up word it also says which vote uses
// it. That explains where a request with text in quotes goes: a word that
// only the functions use keeps it with the chooser.
func runWords(modelPath string, ask []string) error {
	m, c, err := readModel(modelPath)
	if err != nil {
		return err
	}
	if len(ask) == 0 && c.pieceVote != nil {
		defer func() {
			fmt.Println("\nThe words for writing new code, which choose among the pieces:")
			v := c.pieceVote
			for id, name := range v.vocab {
				var also []string
				for _, spelling := range v.spellings() {
					if v.index[spelling] == id {
						also = append(also, spelling)
					}
				}
				if count, counts := isHowMany(name); counts {
					also = []string{"(stands for " + numbersNextToText(count) + ")"}
				}
				fmt.Printf("%-14s %s\n", name, strings.Join(also, " "))
			}
		}()
	}
	members := make([][]string, len(m.vocab))
	for _, spelling := range m.spellings() {
		id := m.index[spelling]
		members[id] = append(members[id], spelling)
	}
	show := func(id int) {
		fmt.Printf("%-14s %s\n", m.vocab[id], strings.Join(members[id], " "))
	}
	if len(ask) == 0 {
		for id := range m.vocab {
			show(id)
		}
		fmt.Printf("%d word families, %d spellings\n", len(m.vocab), len(m.index))
		return nil
	}
	for _, text := range ask {
		for _, w := range words(text) {
			id, ofFunctions := m.index[w]
			pid, ofPieces := 0, false
			_, isNumber := wholeNumber(w)
			if v := c.pieceVote; v != nil {
				if isNumber {
					_, ofPieces = v.index[howMany(1)] // the pieces count the numbers next to a text
				} else {
					pid, ofPieces = v.index[w]
				}
			}
			switch {
			case ofFunctions:
				show(id)
			case ofPieces && isNumber:
				fmt.Printf("%-14s (a number: the pieces see how many numbers stand next to a text, not which)\n", w)
			case ofPieces:
				v := c.pieceVote
				var also []string
				for _, spelling := range v.spellings() {
					if v.index[spelling] == pid {
						also = append(also, spelling)
					}
				}
				fmt.Printf("%-14s %s\n", v.vocab[pid], strings.Join(also, " "))
			default:
				fmt.Printf("%-14s (not a word the model knows)\n", w)
				if digits, ok := spelled[w]; ok && c.pieceVote != nil {
					fmt.Printf("%-14s next to a text in quotes it is read as the number %s\n", "", digits)
				}
				continue
			}
			if c.pieceVote != nil {
				users := "the functions and the pieces"
				if !ofPieces {
					users = "the functions"
				} else if !ofFunctions {
					users = "the pieces"
				}
				fmt.Printf("%-14s used by: %s\n", "", users)
				if digits, ok := spelled[w]; ok {
					fmt.Printf("%-14s next to a text in quotes it is read as the number %s\n", "", digits)
				}
			}
		}
	}
	return nil
}
