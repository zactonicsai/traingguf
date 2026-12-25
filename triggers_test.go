package main

import (
	"bytes"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Every word of the list, typed alone, must get the label it is listed under.
func TestTriggers(t *testing.T) {
	m, data, err := load("training.txt")
	if err != nil {
		t.Fatal(err)
	}
	m.train(data)
	path := filepath.Join(t.TempDir(), "m.gguf")
	saved := m.encode()
	if err := os.WriteFile(path, saved, 0o644); err != nil {
		t.Fatal(err)
	}
	var out bytes.Buffer
	if err := runTriggers(path, &out); err != nil {
		t.Fatal(err)
	}
	text := out.String()
	if !strings.HasPrefix(text, triggersIntro) ||
		!strings.HasSuffix(text, fmt.Sprintf("\n%d trigger words, for %d labels.\n", len(m.vocab), len(m.labels))) {
		t.Errorf("the list starts or ends differently:\n%s", text)
	}

	// The list was made from the model file, so compare with that model.
	got, err := readGGUF(path)
	if err != nil {
		t.Fatal(err)
	}
	groups := strings.Split(strings.TrimPrefix(text, triggersIntro), "\n\n")
	groups = groups[:len(groups)-1] // the last part is the count
	if len(groups) != len(got.labels) {
		t.Fatalf("%d groups for %d labels", len(groups), len(got.labels))
	}
	listed := map[string]bool{}
	for l, group := range groups {
		lines := strings.Split(strings.Trim(group, "\n"), "\n")
		if lines[0] != got.labels[l] {
			t.Fatalf("group %d is headed %q, want %q", l, lines[0], got.labels[l])
		}
		before := 2.0
		for _, line := range lines[1:] {
			fields := strings.Fields(line)
			if len(fields) != 2 || listed[fields[0]] {
				t.Fatalf("bad or repeated line %q", line)
			}
			word := fields[0]
			listed[word] = true
			// What "predict" answers for a sentence of this one word.
			p := got.probs(got.lookup(words(word)))
			if best(p) != l {
				t.Errorf("%s is listed under %s, but alone it gets %s", word, got.labels[l], got.labels[best(p)])
			}
			if want := fmt.Sprintf("  %-15s %.1f%%", word, 100*p[l]); line != want {
				t.Errorf("line %q, want %q", line, want)
			}
			if p[l] > before {
				t.Errorf("%s is surer than the word listed before it", word)
			}
			before = p[l]
		}
	}
	if len(listed) != len(got.vocab) {
		t.Errorf("%d of %d words are listed", len(listed), len(got.vocab))
	}
	if after, err := os.ReadFile(path); err != nil || !bytes.Equal(after, saved) {
		t.Errorf("the model file changed: %v", err)
	}
	if err := runTriggers(filepath.Join(t.TempDir(), "none.gguf"), io.Discard); err == nil {
		t.Error("no error for a missing model file")
	}
}

// A label that no single word leads to is still listed.
func TestTriggersLabelWithoutAWord(t *testing.T) {
	m := newModel([]string{"left", "right", "both"}, []string{"x", "y"})
	copy(m.weights, []float32{2, 0, 0, 2, 1.5, 1.5})
	groups := m.triggers()
	if len(groups[0]) != 1 || groups[0][0].word != "x" || len(groups[1]) != 1 || groups[1][0].word != "y" || len(groups[2]) != 0 {
		t.Fatalf("groups: %+v", groups)
	}
	path := filepath.Join(t.TempDir(), "m.gguf")
	if err := os.WriteFile(path, m.encode(), 0o644); err != nil {
		t.Fatal(err)
	}
	var out bytes.Buffer
	if err := runTriggers(path, &out); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.String(), "\nboth\n  (no single word leads here)\n\n2 trigger words, for 3 labels.\n") {
		t.Errorf("list: %s", out.String())
	}
}
