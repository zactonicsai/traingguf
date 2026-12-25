package main

// Writing new code.
//
// The chooser can only hand back a function it was given. The writer builds
// a program that was never stored: for every text in double quotes it writes
// one piece into main, in the order of the request.
//
// A piece is a tiny example marked "piece: yes". It has one blank for a text
// and can have blanks for numbers: print a text, ask a question, print a
// text three times. Which piece a text gets is decided by a second small
// vote, among the pieces only, on the words that stand around that text.
// Word order matters here: in 'ask "Name?" and say "Hi"', "ask" belongs to
// the first text and "say" to the second. This vote does not see which
// numbers stand next to a text, only how many: 'say "Hi" 3 times' and 'say
// "Hi" 50 times' choose the same piece, and 'print "Sum:" 2 plus 3', with
// two numbers, is not taken for a piece that has room for one. The numbers
// themselves then go into the piece's blanks, the same way a function's
// blanks are filled.
//
// A piece's line can call a helper that takes inputs, such as
// sayTimes("Hello", 3). The writer writes that call with the text and the
// number of the request as its inputs, and the helper comes along. The
// helper can also give back a result, such as add(2, 3), and the line can
// print it.
//
// The model file run by Ollama or llama.cpp holds the chooser only, so new
// code is written by this program and by the two pages.

import (
	"fmt"
	"strings"
)

// A divider ends the words that belong to the text on its left.
var dividers = wordSet("then and , ; .")

// pickPiece runs the vote among the pieces on some words of a request.
func (c *code) pickPiece(ws []string) (int, []float64, error) {
	return c.pieceVote.pickWords(countNumbers(ws))
}

// choosePiece runs the vote among the pieces on a label.
func (c *code) choosePiece(label string) (int, []float64, error) {
	return c.pickPiece(labelWords(label))
}

// spelled holds the numbers that can be written as a word next to a text.
// "one" is not among them: it is too often no number, as in "each one".
var spelled = map[string]string{"two": "2", "three": "3", "four": "4", "five": "5",
	"six": "6", "seven": "7", "eight": "8", "nine": "9", "ten": "10"}

// counted gets the words around a text ready for the writer. A number from
// two to ten that is written as a word is read as that number. The word
// after a number is read in its plural when that is the spelling the pieces
// know, and "one" in front of such a word is read as 1: "1 time" and "one
// time" are read like "1 times".
func (c *code) counted(ws []string) []string {
	for i, w := range ws {
		if digits, ok := spelled[w]; ok {
			ws[i] = digits
		}
	}
	for i := 1; i < len(ws); i++ {
		if _, afterNumber := wholeNumber(ws[i-1]); !afterNumber && ws[i-1] != "one" {
			continue
		}
		if _, known := c.pieceVote.index[ws[i]]; known {
			continue
		}
		if plural := forms(ws[i]); len(plural) > 0 {
			if _, known := c.pieceVote.index[plural[0]]; known {
				ws[i] = plural[0]
				if ws[i-1] == "one" {
					ws[i-1] = "1"
				}
			}
		}
	}
	return ws
}

// namesPiece reports whether one of the words is a word of the pieces. A
// number does not count: it says how many, not what to write.
func (c *code) namesPiece(ws []string) bool {
	for _, w := range ws {
		if _, isNumber := wholeNumber(w); isNumber {
			continue
		}
		if _, known := c.pieceVote.index[w]; known {
			return true
		}
	}
	return false
}

// wantsNewCode reports whether a request is one for the writer: it has text
// in quotes, a word outside the quotes is a word of the pieces, and no word
// outside the quotes points to a stored function alone. "reverse" in
// 'reverse "hello"' is such a word, so that request stays with the chooser.
// A number never decides this either way.
func (c *code) wantsNewCode(m *matcher, request string) bool {
	texts, gaps := textsIn(request)
	if c.pieceVote == nil || len(texts) == 0 {
		return false
	}
	var ws []string
	for _, gap := range gaps {
		ws = append(ws, c.counted(words(gap))...)
	}
	for _, w := range ws {
		if _, isNumber := wholeNumber(w); isNumber {
			continue
		}
		_, ofPieces := c.pieceVote.index[w]
		if _, ofFunctions := m.index[w]; ofFunctions && !ofPieces {
			return false
		}
	}
	return c.namesPiece(ws)
}

// newCode turns a request into steps, one piece for every text in quotes.
// listed names each piece with the values that went into its blanks.
func (c *code) newCode(request string) (steps []step, listed []string, err error) {
	texts, gaps := textsIn(request)

	// The words around each text: those after the last divider in front of
	// it, and those behind it up to the next divider.
	around := make([][]string, len(texts))
	for i, gap := range gaps {
		if err := wholeNumbersOnly(gap); err != nil {
			return nil, nil, err
		}
		ws := c.counted(words(gap))
		switch {
		case i == 0:
			around[0] = append(around[0], ws...)
		case i == len(texts):
			around[i-1] = append(around[i-1], ws...)
		default:
			cut := -1
			for k, w := range ws {
				if dividers[w] {
					cut = k
				}
			}
			if cut >= 0 {
				around[i-1] = append(around[i-1], ws[:cut]...)
			}
			around[i] = append(around[i], ws[cut+1:]...)
		}
	}

	// The words each text is written from. A text whose own words name a
	// piece uses those. A text with only a number of its own uses the words
	// of the text before it with that number. A text with nothing of its
	// own is written just like the text before it. At the start of a
	// request, "the text before it" is the first text whose words name a
	// piece.
	lead := 0
	for lead < len(texts) && !c.namesPiece(around[lead]) {
		lead++
	}
	if lead == len(texts) {
		return nil, nil, errUnknown
	}
	said := around[lead]
	for i, text := range texts {
		switch own := around[i]; {
		case c.namesPiece(own):
			said = own
		case len(numbersIn(own)) > 0:
			var kept []string
			for _, w := range said {
				if _, isNumber := wholeNumber(w); !isNumber {
					kept = append(kept, w)
				}
			}
			said = append(kept, numbersIn(own)...)
		}
		piece, _, _ := c.pickPiece(said)
		e := c.funcs + piece
		ex := c.examples[e]

		// Every number needs a blank to go into. Leaving one out without a
		// word would give a program that does less than was asked for.
		room := 0
		for _, b := range ex.blanks {
			if !b.text {
				room++
			}
		}
		quoted, err := textValue(ex.name, text)
		if err != nil {
			return nil, nil, err
		}
		switch numbers := numbersIn(said); {
		case len(numbers) > 0 && room == 0:
			return nil, nil, fmt.Errorf("%s has no blank for a number, so it cannot use %s with %s. Leave the number out, or add a piece with a blank for a number to %s and train again",
				ex.name, strings.Join(numbers, " and "), quoted, examplesFile)
		case len(numbers) > room:
			takes := "1 number"
			if room > 1 {
				takes = fmt.Sprintf("%d numbers", room)
			}
			return nil, nil, fmt.Errorf("%s takes %s, but the words around %s have %d (%s). Leave only the numbers for that text. If one is for a stored function, such as counting, ask for that in a request of its own",
				ex.name, takes, quoted, len(numbers), strings.Join(numbers, ", "))
		}
		values, err := c.place(e, said, []string{text})
		if err != nil {
			return nil, nil, err
		}
		steps = append(steps, step{e, values})

		entry := ex.name
		source := c.decls[ex.decl]
		for j, b := range ex.blanks {
			if values[j] != "" {
				entry += " " + values[j]
			} else { // the request has no number for this blank
				entry += " (" + source[b.at:b.at+b.size] + " kept)"
			}
		}
		listed = append(listed, entry)
	}
	return steps, listed, nil
}

// written says what a request gets, in one line: the pieces the writer puts
// into main with their values, or in brackets why there are none.
func (c *code) written(m *matcher, request string) string {
	if !c.wantsNewCode(m, request) {
		if class, _, err := m.choose(request); err == nil {
			return "(not new code: the stored function " + c.examples[class].name + ")"
		}
		return "(don't know)"
	}
	_, listed, err := c.newCode(request)
	if err != nil {
		return "(refused: " + err.Error() + ")"
	}
	return strings.Join(listed, ", ")
}

// trainPieces trains the vote among the pieces, if there are any.
func (c *code) trainPieces() {
	if c.pieceVote != nil {
		c.pieceVote.train(c.pieceData)
	}
}
