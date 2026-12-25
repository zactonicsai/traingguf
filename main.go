// txt2gguf trains a small sentence labeler from labeled sentences and stores it
// as a GGUF file that both this program and Ollama can run.
//
//	go run . train training.txt model.gguf
//	go run . predict model.gguf "some sentence"
//	go run . triggers model.gguf
//
// Each line of the training file is: label<TAB>sentence
//
// gguf.go packs the labeler into the GGUF file as a one-layer language model.
// ollama.go writes Ollama Modelfiles and scores Ollama models.
// triggers.go lists every word the model knows and the label it leads to.
package main

import (
	"bufio"
	"fmt"
	"math"
	"math/rand"
	"os"
	"sort"
	"strings"
	"unicode"
)

const (
	epochs    = 200
	learnRate = 0.5
	l2        = 1e-4
)

type example struct {
	label int
	feats []int
}

// model scores a sentence by adding up a weight per label for each of its
// words: score[label] = sum of weights[label][word]. The highest score wins.
type model struct {
	labels  []string
	vocab   []string
	index   map[string]int
	weights []float32 // len(labels) rows of len(vocab)
}

func main() {
	var err error
	switch {
	case len(os.Args) == 4 && os.Args[1] == "train":
		err = runTrain(os.Args[2], os.Args[3])
	case len(os.Args) == 4 && os.Args[1] == "predict":
		err = runPredict(os.Args[2], os.Args[3])
	case len(os.Args) == 5 && os.Args[1] == "modelfile":
		err = runModelfile(os.Args[2], os.Args[3], os.Args[4])
	case len(os.Args) == 4 && os.Args[1] == "score":
		err = runScore(ollamaURL, os.Args[2], os.Args[3])
	case len(os.Args) == 3 && os.Args[1] == "triggers":
		err = runTriggers(os.Args[2], os.Stdout)
	default:
		err = fmt.Errorf(`usage:
  txt2gguf train <training.txt> <model.gguf>
  txt2gguf predict <model.gguf> "sentence"
  txt2gguf modelfile <training.txt> <Modelfile> <model.gguf or base model>
  txt2gguf score <model.gguf or ollama model> <labeled.txt>
  txt2gguf triggers <model.gguf>`)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}

func runTrain(in, out string) error {
	m, data, err := load(in)
	if err != nil {
		return err
	}
	fmt.Printf("%d sentences, %d labels %v, %d words\n", len(data), len(m.labels), m.labels, len(m.vocab))
	m.train(data)

	correct := 0
	for _, ex := range data {
		if best(m.probs(ex.feats)) == ex.label {
			correct++
		}
	}
	fmt.Printf("training accuracy: %.1f%%\n", 100*float64(correct)/float64(len(data)))

	if err := os.WriteFile(out, m.encode(), 0o644); err != nil {
		return err
	}
	fmt.Println("wrote", out)
	return nil
}

func runPredict(path, sentence string) error {
	m, err := readGGUF(path)
	if err != nil {
		return err
	}
	feats := m.lookup(words(sentence))
	if len(feats) == 0 {
		return fmt.Errorf("none of those words appeared in the training file")
	}
	p := m.probs(feats)
	fmt.Printf("prediction: %s\n", m.labels[best(p)])
	for i, l := range m.labels {
		fmt.Printf("  %-15s %.1f%%\n", l, 100*p[i])
	}
	return nil
}

// ---------- reading the text file ----------

type row struct {
	label, sentence string
	toks            []string
}

func readRows(path string) ([]row, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	var rows []row
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 64*1024), 4*1024*1024)
	for n := 1; sc.Scan(); n++ {
		line := sc.Text()
		if n == 1 {
			line = strings.TrimPrefix(line, "\ufeff") // Windows byte-order mark
		}
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		label, sentence, ok := strings.Cut(line, "\t")
		label = strings.TrimSpace(label)
		if !ok || label == "" {
			return nil, fmt.Errorf("line %d: expected label<TAB>sentence, got %q", n, line)
		}
		toks := words(sentence)
		if len(toks) == 0 {
			return nil, fmt.Errorf("line %d: sentence has no words", n)
		}
		rows = append(rows, row{label, strings.TrimSpace(sentence), toks})
	}
	return rows, sc.Err()
}

func load(path string) (*model, []example, error) {
	rows, err := readRows(path)
	if err != nil {
		return nil, nil, err
	}
	labelSet, vocabSet := map[string]bool{}, map[string]bool{}
	for _, r := range rows {
		labelSet[r.label] = true
		for _, t := range r.toks {
			vocabSet[t] = true
		}
	}
	if len(labelSet) < 2 {
		return nil, nil, fmt.Errorf("need at least 2 different labels, found %d", len(labelSet))
	}

	m := newModel(sortedKeys(labelSet), sortedKeys(vocabSet))
	labelIndex := map[string]int{}
	for i, l := range m.labels {
		labelIndex[l] = i
	}
	var data []example
	for _, r := range rows {
		data = append(data, example{labelIndex[r.label], m.lookup(r.toks)})
	}
	return m, data, nil
}

// words splits a sentence the way llama.cpp's word-piece tokenizer does, so
// this program and Ollama see the same words: lowercase, split on spaces, with
// each punctuation mark, ASCII symbol and CJK character as a word of its own.
func words(s string) []string {
	var out []string
	var cur []rune
	flush := func() {
		if len(cur) > 0 {
			out = append(out, string(cur))
			cur = cur[:0]
		}
	}
	for _, r := range s {
		switch {
		case unicode.IsSpace(r):
			flush()
		case r == 0 || r == unicode.ReplacementChar || unicode.Is(unicode.C, r):
			// dropped
		case unicode.IsPunct(r) || (r < 0x7F && unicode.IsSymbol(r)) || isCJK(r):
			flush()
			out = append(out, string(r))
		default:
			cur = append(cur, unicode.ToLower(r))
		}
	}
	flush()
	return out
}

func isCJK(r rune) bool {
	return (r >= 0x4E00 && r <= 0x9FFF) || (r >= 0x3400 && r <= 0x4DBF) ||
		(r >= 0x20000 && r <= 0x2A6DF) || (r >= 0x2A700 && r <= 0x2B73F) ||
		(r >= 0x2B740 && r <= 0x2B81F) || (r >= 0x2B920 && r <= 0x2CEAF) ||
		(r >= 0xF900 && r <= 0xFAFF) || (r >= 0x2F800 && r <= 0x2FA1F)
}

func sortedKeys(set map[string]bool) []string {
	out := make([]string, 0, len(set))
	for k := range set {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

// ---------- the labeler ----------

func newModel(labels, vocab []string) *model {
	m := &model{
		labels:  labels,
		vocab:   vocab,
		index:   make(map[string]int, len(vocab)),
		weights: make([]float32, len(labels)*len(vocab)),
	}
	for i, t := range vocab {
		m.index[t] = i
	}
	return m
}

// lookup returns the known words of a sentence. A repeated word counts twice.
func (m *model) lookup(toks []string) []int {
	var out []int
	for _, t := range toks {
		if i, ok := m.index[t]; ok {
			out = append(out, i)
		}
	}
	return out
}

func (m *model) probs(feats []int) []float64 {
	x := 1 / math.Sqrt(float64(max(len(feats), 1)))
	p := make([]float64, len(m.labels))
	hi := math.Inf(-1)
	for l := range p {
		sum := 0.0
		for _, f := range feats {
			sum += float64(m.weights[l*len(m.vocab)+f]) * x
		}
		p[l] = sum
		hi = math.Max(hi, sum)
	}
	total := 0.0
	for l := range p {
		p[l] = math.Exp(p[l] - hi)
		total += p[l]
	}
	for l := range p {
		p[l] /= total
	}
	return p
}

func (m *model) train(data []example) {
	rng := rand.New(rand.NewSource(1))
	for e := 0; e < epochs; e++ {
		for _, i := range rng.Perm(len(data)) {
			ex := data[i]
			x := 1 / math.Sqrt(float64(len(ex.feats)))
			for l, p := range m.probs(ex.feats) {
				grad := p
				if l == ex.label {
					grad--
				}
				for _, f := range ex.feats {
					w := &m.weights[l*len(m.vocab)+f]
					*w -= float32(learnRate * (grad*x + l2*float64(*w)))
				}
			}
		}
	}
}

func best(p []float64) int {
	b := 0
	for i := range p {
		if p[i] > p[b] {
			b = i
		}
	}
	return b
}
