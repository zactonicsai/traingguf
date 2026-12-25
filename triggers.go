package main

// Trigger words.
//
// "triggers" lists every word the model knows under the label it leads to:
// the label a sentence gets when that word is the only known word in it.
// The list shows how the model will respond before you ask it anything.

import (
	"fmt"
	"io"
	"sort"
)

// trigger is one word and how sure the model is of its label, from 0 to 1,
// when the word stands alone.
type trigger struct {
	word string
	sure float64
}

// triggers sorts the words of a model by the label each one picks on its
// own. It returns one list per label, the surest word first.
func (m *model) triggers() [][]trigger {
	groups := make([][]trigger, len(m.labels))
	for id, word := range m.vocab {
		p := m.probs([]int{id})
		label := best(p)
		groups[label] = append(groups[label], trigger{word, p[label]})
	}
	for _, group := range groups {
		sort.SliceStable(group, func(a, b int) bool {
			if group[a].sure != group[b].sure {
				return group[a].sure > group[b].sure
			}
			return group[a].word < group[b].word
		})
	}
	return groups
}

const triggersIntro = `Trigger words: every word the model knows, and the label it leads to.

A sentence with one of these words alone gets the label the word is listed
under. The percentage says how sure the model is with that word alone. In a
longer sentence every known word votes, so a word can be outvoted by the
others.
`

// runTriggers prints the trigger words of a model file.
func runTriggers(path string, out io.Writer) error {
	m, err := readGGUF(path)
	if err != nil {
		return err
	}
	fmt.Fprint(out, triggersIntro)
	for label, group := range m.triggers() {
		fmt.Fprintf(out, "\n%s\n", m.labels[label])
		if len(group) == 0 {
			fmt.Fprintln(out, "  (no single word leads here)")
		}
		for _, t := range group {
			fmt.Fprintf(out, "  %-15s %.1f%%\n", t.word, 100*t.sure)
		}
	}
	fmt.Fprintf(out, "\n%d trigger words, for %d labels.\n", len(m.vocab), len(m.labels))
	return nil
}
