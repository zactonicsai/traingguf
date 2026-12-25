package main

// The model file. It is a GGUF file holding a one-layer language model in the
// "llama" architecture, so Ollama and llama.cpp can load it:
//
//   - Tokenizer: one token per spelling the model knows, so a request
//     becomes its words. Words the model has not seen become [UNK].
//   - Embedding: each word token carries its weight for every function.
//     The spellings of one word family carry the same weights.
//   - Attention: every position looks at all tokens equally, which averages
//     those weights into one score per function.
//   - Output: each example's whole program is a single token. The token for
//     the function with the highest score wins, and then the model stops.
//
// A request therefore gets the same program here and in Ollama. The parts
// for building programs with several functions are stored in the file too,
// and so is the place of every blank. Filling blanks is done by this program
// after the choice is made: an answer that is one stored token cannot carry
// a new number, so Ollama answers with the example's own values.
//
// The pieces for writing new code, and the small vote that chooses among
// them, are stored as plain entries next to the rest. Ollama does not use
// them: new code is written by this program. The same goes for what the
// test programs are made of: the input and output lines of every example
// and the test lines of the helper functions.

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"io"
	"math"
	"os"
	"strconv"
	"strings"
)

const (
	alignment = 32

	// GGUF metadata value types.
	typeUint32  = 4
	typeInt32   = 5
	typeFloat32 = 6
	typeBool    = 7
	typeString  = 8
	typeArray   = 9

	// Token types.
	tokenNormal  = 1
	tokenUnknown = 2
	tokenControl = 3

	// Special token ids. Then come the family names, the other spellings
	// of each family, and one token per program.
	tokPad, tokUnk, tokBos, tokSep, tokEos, tokMask = 0, 1, 2, 3, 4, 5
	numSpecial                                      = 6

	wordMark = "\u2581" // llama.cpp marks the start of a word with this

	// What Ollama answers when it knows none of the words in a request.
	unknownText = "// I don't know how to write that yet.\n// Add an example function with labels to examples/functions.go, then train again.\n"

	// Shows the model only the newest message, so earlier chat turns don't
	// leak into the choice.
	chatTemplate = `{% for message in messages %}{% if loop.last %}{{ message['content'] }}{% endif %}{% endfor %}`

	// Output scales. Scores are multiplied by gain so the best function wins
	// clearly; the rest keep every other token far behind.
	gain        = 1e5
	programBase = 2 * gain // lifts every program above the other tokens
	afterAnswer = 10 * gain
	unknownBy   = 10 // how far the "don't know" answer leads when no word is known
)

// encode packs the matcher and the program pieces into a GGUF file.
func encode(m *matcher, c *code) []byte {
	nc, nv := m.classes, len(m.vocab)

	// Embedding layout: word weights, then scores, then two helpers.
	dim := (2*nc + 2 + 7) / 8 * 8
	score, flag, fill := nc, 2*nc, 2*nc+1

	tokens := []string{"[PAD]", "[UNK]", "[BOS]", "[SEP]", "[EOS]", "[MASK]"}
	types := []int32{tokenControl, tokenUnknown, tokenControl, tokenControl, tokenControl, tokenControl}
	for _, w := range m.vocab {
		tokens = append(tokens, wordMark+w)
	}
	spellings := m.spellings()
	familyOf := make([]string, len(spellings)) // the family each one belongs to
	for i, w := range spellings {
		tokens = append(tokens, wordMark+w)
		familyOf[i] = m.vocab[m.index[w]]
	}
	for i := 0; i < nc; i++ {
		tokens = append(tokens, c.program([]int{i}))
	}
	tokens = append(tokens, unknownText)
	for len(types) < len(tokens) {
		types = append(types, tokenNormal)
	}

	// Scale the weights so no word uses more than half of a vector's length.
	longest := 0.0
	for w := 0; w < nv; w++ {
		sq := 0.0
		for cl := 0; cl < nc; cl++ {
			sq += sqr(m.weights[cl*nv+w])
		}
		longest = math.Max(longest, math.Sqrt(sq))
	}
	half := math.Sqrt(float64(dim) / 2)
	scale := float32(1)
	if longest > 0 {
		scale = float32(half / longest)
	}

	// Every embedding gets the same length, so the model's normalization
	// treats all tokens alike; the "fill" entry makes up the difference.
	embd := make([]float32, len(tokens)*dim)
	head := make([]float32, len(tokens)*dim)
	firstProgram := numSpecial + nv + len(spellings)
	for t := range tokens {
		e, h := embd[t*dim:(t+1)*dim], head[t*dim:(t+1)*dim]
		used := 0.0
		switch {
		case t == tokEos:
			h[flag] = gain // wins right after an answer
		case t >= firstProgram:
			e[flag] = float32(half)
			used = sqr(e[flag])
			h[fill] = programBase
			h[flag] = -afterAnswer
			if cl := t - firstProgram; cl < nc {
				h[score+cl] = gain
			} else {
				h[fill] += float32(unknownBy / half)
			}
		case t >= numSpecial:
			w := t - numSpecial
			if w >= nv {
				w = m.index[spellings[w-nv]] // a spelling carries its family's weights
			}
			for cl := 0; cl < nc; cl++ {
				e[cl] = scale * m.weights[cl*nv+w]
				used += sqr(e[cl])
			}
		}
		e[fill] = float32(math.Sqrt(float64(dim) - used))
	}

	ones := make([]float32, dim)
	identity := make([]float32, dim*dim)
	toScore := make([]float32, dim*dim) // moves averaged word weights into the score entries
	for i := range ones {
		ones[i] = 1
		identity[i*dim+i] = 1
	}
	for cl := 0; cl < nc; cl++ {
		toScore[(score+cl)*dim+cl] = 1
	}
	zeros := make([]float32, dim*dim)

	tensors := []struct {
		name string
		dims []int
		data []float32
	}{
		{"token_embd.weight", []int{dim, len(tokens)}, embd},
		{"blk.0.attn_norm.weight", []int{dim}, ones},
		{"blk.0.attn_q.weight", []int{dim, dim}, zeros},
		{"blk.0.attn_k.weight", []int{dim, dim}, zeros},
		{"blk.0.attn_v.weight", []int{dim, dim}, identity},
		{"blk.0.attn_output.weight", []int{dim, dim}, toScore},
		{"blk.0.ffn_norm.weight", []int{dim}, ones},
		{"blk.0.ffn_gate.weight", []int{dim, dim}, zeros},
		{"blk.0.ffn_up.weight", []int{dim, dim}, zeros},
		{"blk.0.ffn_down.weight", []int{dim, dim}, zeros},
		{"output_norm.weight", []int{dim}, ones},
		{"output.weight", []int{dim, len(tokens)}, head},
	}

	// What it takes to write programs: every example, functions first and
	// then the pieces.
	names := make([]string, len(c.examples))
	parts := make([]string, len(names))   // the example's declaration number, then the ones it needs
	imports := make([]string, len(names)) // one import line per line
	blanks := make([]string, len(names))  // per blank: kind, place, size and, for numbers, smallest and largest
	cues := make([]string, len(names))    // per blank, after a semicolon: the words that stand before its number
	for i, ex := range c.examples {
		for _, b := range ex.blanks {
			kind := "number"
			if b.text {
				kind = "text"
			}
			blanks[i] += fmt.Sprintf("%s %d %d %d %d ", kind, b.at, b.size, b.min, b.max)
			cues[i] += ";" + strings.Join(b.cues, " ")
		}
		names[i] = ex.name
		parts[i] = strconv.Itoa(ex.decl)
		for _, d := range ex.needs {
			parts[i] += " " + strconv.Itoa(d)
		}
		imports[i] = strings.Join(ex.imports, "\n")
	}

	w := &writer{}
	w.WriteString("GGUF")
	w.num(uint32(3))
	w.num(uint64(len(tensors)))
	countAt := w.Len()
	w.num(uint64(0)) // metadata count, filled in below

	w.kv("general.architecture", "llama")
	w.kv("general.name", "txt2gguf code writer")
	w.kv("codegen.functions", names)
	w.kv("codegen.parts", parts)
	w.kv("codegen.imports", imports)
	w.kv("codegen.declarations", c.decls)
	w.kv("codegen.blanks", blanks)
	w.kv("codegen.blank_cues", cues)
	// For the test programs: what is typed into each example and what it
	// must print, one line each, and each helper's name and test lines.
	typed, printed := make([]string, len(names)), make([]string, len(names))
	for i, ex := range c.examples {
		for _, line := range ex.input {
			typed[i] += line + "\n"
		}
		for _, line := range ex.output {
			printed[i] += line + "\n"
		}
	}
	tests := make([]string, len(c.decls))
	for d := range c.decls {
		if d < len(c.checks) && len(c.checks[d]) > 0 {
			tests[d] = c.names[d] + "\n"
			for _, k := range c.checks[d] {
				tests[d] += k.call + "\t" + k.want + "\n"
			}
		}
	}
	w.kv("codegen.inputs", typed)
	w.kv("codegen.outputs", printed)
	w.kv("codegen.tests", tests)
	w.kv("codegen.function_count", uint32(nc))
	w.kv("codegen.word_count", uint32(nv))
	w.kv("codegen.spelling_family", familyOf)
	if v := c.pieceVote; v != nil {
		var also []string // "spelling family" for the spellings that are not family names
		for _, spelling := range v.spellings() {
			also = append(also, spelling+" "+v.vocab[v.index[spelling]])
		}
		points := make([]string, len(v.vocab)) // per family, its points for each piece
		for f := range v.vocab {
			for p := 0; p < v.classes; p++ {
				points[f] += strconv.FormatFloat(float64(v.weights[p*len(v.vocab)+f]), 'g', -1, 32) + " "
			}
		}
		w.kv("codegen.piece_words", v.vocab)
		w.kv("codegen.piece_spellings", also)
		w.kv("codegen.piece_points", points)
	}
	w.kv("codegen.scale", scale)
	w.kv("general.file_type", uint32(0)) // all F32
	w.kv("general.alignment", uint32(alignment))
	w.kv("llama.context_length", uint32(4096))
	w.kv("llama.embedding_length", uint32(dim))
	w.kv("llama.feed_forward_length", uint32(dim))
	w.kv("llama.block_count", uint32(1))
	w.kv("llama.attention.head_count", uint32(1))
	w.kv("llama.attention.head_count_kv", uint32(1))
	w.kv("llama.attention.layer_norm_rms_epsilon", float32(1e-5))
	w.kv("llama.rope.dimension_count", uint32(dim))
	w.kv("llama.vocab_size", uint32(len(tokens)))
	w.kv("tokenizer.ggml.model", "bert")
	w.kv("tokenizer.ggml.tokens", tokens)
	w.kv("tokenizer.ggml.token_type", types)
	w.kv("tokenizer.ggml.padding_token_id", uint32(tokPad))
	w.kv("tokenizer.ggml.unknown_token_id", uint32(tokUnk))
	w.kv("tokenizer.ggml.bos_token_id", uint32(tokBos))
	w.kv("tokenizer.ggml.seperator_token_id", uint32(tokSep)) // llama.cpp's spelling
	w.kv("tokenizer.ggml.eos_token_id", uint32(tokEos))
	w.kv("tokenizer.ggml.mask_token_id", uint32(tokMask))
	w.kv("tokenizer.ggml.normalizer.lowercase", true)
	w.kv("tokenizer.ggml.normalizer.strip_accents", false)
	w.kv("tokenizer.chat_template", chatTemplate)
	binary.LittleEndian.PutUint64(w.Bytes()[countAt:], uint64(w.kvs))

	offset := 0
	for _, t := range tensors {
		w.str(t.name)
		w.num(uint32(len(t.dims)))
		for _, d := range t.dims { // GGUF lists the fastest-changing dimension first
			w.num(uint64(d))
		}
		w.num(uint32(0)) // F32
		w.num(uint64(offset))
		offset += alignUp(4 * len(t.data))
	}
	for _, t := range tensors {
		w.pad()
		w.num(t.data)
	}
	w.pad()
	return w.Bytes()
}

func sqr(v float32) float64 { return float64(v) * float64(v) }

func alignUp(n int) int { return (n + alignment - 1) / alignment * alignment }

type writer struct {
	bytes.Buffer
	kvs int
}

func (w *writer) num(v any) { binary.Write(&w.Buffer, binary.LittleEndian, v) }

func (w *writer) str(s string) {
	w.num(uint64(len(s)))
	w.WriteString(s)
}

func (w *writer) pad() {
	for w.Len()%alignment != 0 {
		w.WriteByte(0)
	}
}

// kv writes one metadata entry.
func (w *writer) kv(key string, value any) {
	w.kvs++
	w.str(key)
	switch v := value.(type) {
	case string:
		w.num(uint32(typeString))
		w.str(v)
	case uint32:
		w.num(uint32(typeUint32))
		w.num(v)
	case float32:
		w.num(uint32(typeFloat32))
		w.num(v)
	case bool:
		w.num(uint32(typeBool))
		w.num(v)
	case []string:
		w.num(uint32(typeArray))
		w.num(uint32(typeString))
		w.num(uint64(len(v)))
		for _, s := range v {
			w.str(s)
		}
	case []int32:
		w.num(uint32(typeArray))
		w.num(uint32(typeInt32))
		w.num(uint64(len(v)))
		w.num(v)
	default:
		panic(fmt.Sprintf("unsupported metadata type %T", value))
	}
}

// ---------- reading the model file back ----------

type reader struct {
	*bytes.Reader
	err error
}

func (r *reader) num(v any) {
	if r.err == nil {
		r.err = binary.Read(r.Reader, binary.LittleEndian, v)
	}
}
func (r *reader) u32() (v uint32) { r.num(&v); return }
func (r *reader) u64() (v uint64) { r.num(&v); return }

func (r *reader) str() string {
	n := r.u64()
	if r.err == nil && n > uint64(r.Len()) {
		r.err = io.ErrUnexpectedEOF
	}
	if r.err != nil {
		return ""
	}
	b := make([]byte, n)
	_, r.err = io.ReadFull(r.Reader, b)
	return string(b)
}

// value reads a metadata value: a string, a []string, or a number as float64.
// Other values are skipped and returned as nil.
func (r *reader) value(t uint32) any {
	sizes := map[uint32]int64{0: 1, 1: 1, 2: 2, 3: 2, typeInt32: 4, typeBool: 1, 10: 8, 11: 8, 12: 8}
	switch t {
	case typeString:
		return r.str()
	case typeUint32:
		return float64(r.u32())
	case typeFloat32:
		var v float32
		r.num(&v)
		return float64(v)
	case typeArray:
		out := []string{}
		elem := r.u32()
		for n := r.u64(); n > 0 && r.err == nil; n-- {
			if s, ok := r.value(elem).(string); ok {
				out = append(out, s)
			}
		}
		return out
	}
	if sizes[t] == 0 && r.err == nil {
		r.err = fmt.Errorf("unknown metadata type %d", t)
	}
	r.Seek(sizes[t], io.SeekCurrent)
	return nil
}

// readModel loads a model file written by encode.
func readModel(path string) (*matcher, *code, error) {
	raw, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		return nil, nil, fmt.Errorf("there is no model yet (%s is missing); run train first", path)
	}
	if err != nil {
		return nil, nil, err
	}
	if !bytes.HasPrefix(raw, []byte("GGUF")) {
		return nil, nil, fmt.Errorf("%s is not a GGUF file", path)
	}
	r := &reader{Reader: bytes.NewReader(raw[4:])}
	if v := r.u32(); v != 3 {
		return nil, nil, fmt.Errorf("unsupported GGUF version %d", v)
	}
	nTensors, nKV := r.u64(), r.u64()

	meta := map[string]any{}
	for i := uint64(0); i < nKV && r.err == nil; i++ {
		key := r.str()
		meta[key] = r.value(r.u32())
	}
	embdAt, dim := -1, 0
	for i := uint64(0); i < nTensors && r.err == nil; i++ {
		name := r.str()
		dims := make([]uint64, r.u32()%8)
		r.num(dims)
		r.u32() // tensor type, always F32 here
		if offset := r.u64(); name == "token_embd.weight" && len(dims) == 2 {
			embdAt, dim = int(offset), int(dims[0])
		}
	}
	if r.err != nil {
		return nil, nil, fmt.Errorf("reading %s: %w", path, r.err)
	}

	names, _ := meta["codegen.functions"].([]string)
	parts, _ := meta["codegen.parts"].([]string)
	imports, _ := meta["codegen.imports"].([]string)
	decls, _ := meta["codegen.declarations"].([]string)
	blanks, _ := meta["codegen.blanks"].([]string)
	cues, _ := meta["codegen.blank_cues"].([]string)
	familyOf, _ := meta["codegen.spelling_family"].([]string)
	funcs := len(names) // older files hold functions only
	if n, ok := meta["codegen.function_count"].(float64); ok {
		funcs = int(n)
	}
	tokens, _ := meta["tokenizer.ggml.tokens"].([]string)
	nv, _ := meta["codegen.word_count"].(float64)
	scale, _ := meta["codegen.scale"].(float64)
	wrong := fmt.Errorf("%s was not made by this program; run train to make a model", path)
	if funcs < 2 || funcs > len(names) || len(parts) != len(names) || len(imports) != len(names) || scale <= 0 ||
		embdAt < 0 || dim < funcs || numSpecial+int(nv)+len(familyOf) > len(tokens) ||
		(blanks != nil && len(blanks) != len(names)) || (cues != nil && len(cues) != len(names)) {
		return nil, nil, wrong
	}

	c := &code{decls: decls, funcs: funcs}
	typed, _ := meta["codegen.inputs"].([]string)
	printed, _ := meta["codegen.outputs"].([]string)
	tests, _ := meta["codegen.tests"].([]string)
	if c.noTests = typed == nil || printed == nil || tests == nil; !c.noTests {
		if len(typed) != len(names) || len(printed) != len(names) || len(tests) != len(decls) {
			return nil, nil, wrong
		}
		c.names, c.checks = make([]string, len(decls)), make([][]check, len(decls))
		for d, text := range tests {
			lines := strings.Split(strings.TrimSuffix(text, "\n"), "\n")
			if text == "" {
				continue
			}
			c.names[d] = lines[0]
			for _, line := range lines[1:] {
				call, want, ok := strings.Cut(line, "\t")
				if !ok {
					return nil, nil, wrong
				}
				c.checks[d] = append(c.checks[d], check{call, want})
			}
		}
	}
	lines := func(text string) []string {
		if text == "" {
			return nil
		}
		return strings.Split(strings.TrimSuffix(text, "\n"), "\n")
	}
	for i, name := range names {
		ex := example{name: name, piece: i >= funcs}
		if !c.noTests {
			ex.input, ex.output = lines(typed[i]), lines(printed[i])
		}
		for j, field := range strings.Fields(parts[i]) {
			d, err := strconv.Atoi(field)
			if err != nil || d < 0 || d >= len(decls) {
				return nil, nil, wrong
			}
			if j == 0 {
				ex.decl = d
			} else {
				ex.needs = append(ex.needs, d)
			}
		}
		if imports[i] != "" {
			ex.imports = strings.Split(imports[i], "\n")
		}
		if blanks != nil {
			fields := strings.Fields(blanks[i])
			for ; len(fields) >= 5; fields = fields[5:] {
				b := blank{text: fields[0] == "text"}
				for j, to := range []*int{&b.at, &b.size, &b.min, &b.max} {
					if *to, err = strconv.Atoi(fields[j+1]); err != nil {
						return nil, nil, wrong
					}
				}
				if b.at < 0 || b.size < 1 || b.at+b.size > len(decls[ex.decl]) {
					return nil, nil, wrong
				}
				ex.blanks = append(ex.blanks, b)
			}
			if len(fields) != 0 {
				return nil, nil, wrong
			}
		}
		if cues != nil && cues[i] != "" {
			each := strings.Split(cues[i], ";")[1:]
			if len(each) != len(ex.blanks) {
				return nil, nil, wrong
			}
			for b := range ex.blanks {
				if words := strings.Fields(each[b]); len(words) > 0 {
					ex.blanks[b].cues = words
				}
			}
		}
		c.examples = append(c.examples, ex)
	}

	vocab := make([]string, int(nv))
	for i := range vocab {
		vocab[i] = strings.TrimPrefix(tokens[numSpecial+i], wordMark)
	}
	if words, ok := meta["codegen.piece_words"].([]string); ok && funcs < len(names) {
		also, _ := meta["codegen.piece_spellings"].([]string)
		points, _ := meta["codegen.piece_points"].([]string)
		v := newMatcher(len(names)-funcs, words)
		if len(points) != len(words) {
			return nil, nil, wrong
		}
		for _, pair := range also {
			spelling, name, _ := strings.Cut(pair, " ")
			id, ok := v.index[name]
			if !ok {
				return nil, nil, wrong
			}
			v.index[spelling] = id
		}
		for f := range words {
			fields := strings.Fields(points[f])
			if len(fields) != v.classes {
				return nil, nil, wrong
			}
			for p, field := range fields {
				value, err := strconv.ParseFloat(field, 32)
				if err != nil {
					return nil, nil, wrong
				}
				v.weights[p*len(words)+f] = float32(value)
			}
		}
		c.pieceVote = v
	}

	m := newMatcher(funcs, vocab)
	for i, name := range familyOf {
		id, ok := m.index[name]
		if !ok {
			return nil, nil, wrong
		}
		m.index[strings.TrimPrefix(tokens[numSpecial+len(vocab)+i], wordMark)] = id
	}
	embd := make([]float32, len(tokens)*dim)
	dataAt := alignUp(len(raw) - r.Len())
	r.Reader = bytes.NewReader(raw)
	r.Seek(int64(dataAt+embdAt), io.SeekStart)
	r.num(embd)
	if r.err != nil {
		return nil, nil, fmt.Errorf("reading %s: %w", path, r.err)
	}
	for w := range vocab {
		for cl := 0; cl < funcs; cl++ {
			m.weights[cl*len(vocab)+w] = float32(float64(embd[(numSpecial+w)*dim+cl]) / scale)
		}
	}
	return m, c, nil
}
