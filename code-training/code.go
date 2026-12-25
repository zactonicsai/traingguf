package main

// Reading the example functions and writing programs from them.
//
// The examples file is ordinary Go. A function whose comment has "label:"
// lines is a training example. Every other declaration is a base helper that
// is added to a program only when a chosen function uses it. "blank:" lines
// mark values a request can change; blanks.go explains them. A function with
// "piece: yes" is a piece: its lines are written straight into main, once
// for every text in a request, which is how the program writes new code
// (writer.go). A piece has one blank for the text and can have blanks for
// numbers, such as how many times to print it.
//
// A helper is a declaration without labels. A helper function that gives
// back a result can have "test:" lines, each a call and the result it must
// give: area(3, 4) = 12. They are run when training, and they go into the
// test program of every program that uses the helper (tests.go).

import (
	"bytes"
	"fmt"
	"go/ast"
	"go/format"
	"go/parser"
	"go/token"
	"os"
	"sort"
	"strings"
)

// example is one labeled function.
type example struct {
	name    string
	labels  []string // requests that should produce this function
	input   []string // lines typed into the program when it is checked
	output  []string // text the program must then print, in this order
	blanks  []blank  // values in the function a request can change
	piece   bool     // its lines are written into main instead of being called
	decl    int      // where the function is in code.decls
	needs   []int    // other declarations it uses, directly or through helpers
	imports []string // import lines for all of that, such as `"fmt"`
}

// code is everything needed to write programs.
// A check is one "test:" line of a helper function: a call, and the result
// it must give.
type check struct {
	call string // Go source, such as area(3, 4)
	want string // Go source, such as 12
}

type code struct {
	decls    []string   // each declaration in the examples file, ready to paste into a program
	names    []string   // the name of each declaration
	checks   [][]check  // the test lines of each declaration
	needsOf  [][]int    // for each declaration, the others it uses; only known while training
	linesOf  [][]string // and the import lines for all of that
	noTests  bool       // the model file is from before test programs were written
	examples []example
	funcs    int // the first funcs examples are functions to choose from; the rest are pieces

	pieceVote *matcher // chooses among the pieces; nil when there are none
	pieceData []sample // its training data
}

func parseFile(path string) (*code, error) {
	src, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	return parseSource(path, src)
}

func parseSource(name string, src []byte) (*code, error) {
	// Format first, so every program comes out gofmt-clean however the
	// examples were typed.
	src, err := format.Source(bytes.ReplaceAll(src, []byte("\r\n"), []byte("\n")))
	if err != nil {
		return nil, fmt.Errorf("%s is not valid Go: %v", name, err)
	}
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, name, src, parser.ParseComments)
	if err != nil {
		return nil, fmt.Errorf("%s is not valid Go: %v", name, err)
	}
	offset := func(p token.Pos) int { return fset.Position(p).Offset }

	// How each imported package is written in an import block, by the name
	// the code uses for it: fmt -> "fmt".
	imports := map[string]string{}
	for _, spec := range file.Imports {
		path := strings.Trim(spec.Path.Value, "\"`")
		pkg, line := path[strings.LastIndex(path, "/")+1:], spec.Path.Value
		if spec.Name != nil {
			pkg, line = spec.Name.Name, spec.Name.Name+" "+line
		}
		imports[pkg] = line
	}

	c := &code{}
	var nodes []ast.Decl
	owner := map[any]int{} // what an identifier refers to -> index of its declaration
	seenLabel := map[string]string{}
	seenTest := map[string]string{}
	for _, d := range file.Decls {
		at := len(nodes)
		var doc *ast.CommentGroup
		var fn *ast.FuncDecl
		switch d := d.(type) {
		case *ast.FuncDecl:
			if d.Recv != nil {
				return nil, fmt.Errorf("%s: %s is a method; use plain functions instead", name, d.Name.Name)
			}
			if d.Name.Name == "main" || d.Name.Name == "init" {
				return nil, fmt.Errorf("%s: remove func %s; the program's main is written for you", name, d.Name.Name)
			}
			doc, fn = d.Doc, d
			owner[d] = at
		case *ast.GenDecl:
			if d.Tok == token.IMPORT {
				continue
			}
			doc = d.Doc
			for _, spec := range d.Specs {
				owner[spec] = at
			}
		}
		nodes = append(nodes, d)

		// Take the declaration to the end of its last line, to keep a
		// trailing comment.
		end := offset(d.End())
		if nl := bytes.IndexByte(src[end:], '\n'); nl >= 0 {
			end += nl
		}
		start := offset(d.Pos())
		body := strings.TrimRight(string(src[start:end]), " \t")
		c.names, c.checks = append(c.names, declName(d)), append(c.checks, nil)
		if doc == nil {
			c.decls = append(c.decls, body)
			continue
		}
		lines := splitDoc(string(src[offset(doc.Pos()):offset(doc.End())]))
		kept, labels, input, output, blankLines, pieceLine := lines.kept, lines.labels, lines.input, lines.output, lines.blanks, lines.piece
		if kept != "" {
			start -= len(kept) + 1
			body = kept + "\n" + body
		}
		c.decls = append(c.decls, body)
		if len(labels) == 0 {
			if len(input)+len(output)+len(blankLines)+len(pieceLine) > 0 {
				return nil, fmt.Errorf("%s: %s has input, output, blank or piece lines but no label lines", name, declName(d))
			}
			if len(lines.tests) > 0 {
				if c.checks[at], err = parseChecks(fn, declName(d), lines.tests); err != nil {
					return nil, fmt.Errorf("%s: %v", name, err)
				}
				if other, used := seenTest[testName(declName(d))]; used || testName(declName(d)) == "TestProgram" {
					return nil, fmt.Errorf("%s: the tests of %s would be named %s, and that name is taken%s; give the function another name", name, declName(d), testName(declName(d)), other)
				}
				seenTest[testName(declName(d))] = " by " + declName(d)
			}
			continue
		}
		if len(lines.tests) > 0 {
			return nil, fmt.Errorf("%s: %s has test lines, but they belong on helper functions that give back a result. An example function is checked with its input and output lines", name, declName(d))
		}

		if fn == nil {
			return nil, fmt.Errorf("%s: label lines belong on functions, not on %s", name, declName(d))
		}
		if fn.Type.Params.NumFields() > 0 || fn.Type.Results.NumFields() > 0 || fn.Type.TypeParams != nil {
			return nil, fmt.Errorf("%s: %s must be written as func %s() with nothing in the brackets and no result, because main calls it that way", name, fn.Name.Name, fn.Name.Name)
		}
		ex := example{name: fn.Name.Name, input: input, output: output, decl: at}
		ex.blanks, err = findBlanks(fn, blankLines, func(p token.Pos) int { return offset(p) - start })
		if err != nil {
			return nil, fmt.Errorf("%s: %s: %v", name, ex.name, err)
		}
		for _, label := range labels {
			if len(words(label)) == 0 {
				return nil, fmt.Errorf("%s: %s has an empty label", name, ex.name)
			}
			// A function's label votes with its words, a piece's label also
			// with how many numbers it has.
			voting := functionWords(label)
			if len(pieceLine) > 0 {
				voting = pieceWords(label)
			}
			if len(voting) == 0 {
				return nil, fmt.Errorf("%s: the label %q of %s has no word that votes; joining words such as \"the\", numbers and text in quotes do not count", name, label, ex.name)
			}
			key := strings.Join(words(label), " ")
			switch other, used := seenLabel[key]; {
			case !used:
				seenLabel[key] = ex.name
				ex.labels = append(ex.labels, label)
			case other != ex.name:
				return nil, fmt.Errorf("%s: %s and %s share the label %q; a label can only point to one function", name, other, ex.name, label)
			}
		}
		ex.learnCues(body)
		if len(pieceLine) > 0 {
			if len(pieceLine) != 1 || pieceLine[0] != "yes" {
				return nil, fmt.Errorf("%s: %s: write the piece line as \"piece: yes\"", name, ex.name)
			}
			texts := 0
			for _, b := range ex.blanks {
				if b.text {
					texts++
				}
			}
			if texts != 1 {
				return nil, fmt.Errorf("%s: %s is a piece, so it needs exactly one blank for text in double quotes; it has %d. It can have blanks for numbers as well", name, ex.name, texts)
			}
			// A number in a label teaches the writer that requests for this
			// piece carry a number, so the piece must have a place for it.
			for _, label := range ex.labels {
				if len(numbersIn(labelWords(label))) > 0 && !ex.takes(false) {
					return nil, fmt.Errorf("%s: the label %q of %s has a number in it, but %s has no blank for a number; add a blank line for the number, or take it out of the label", name, label, ex.name, ex.name)
				}
			}
			ex.piece = true
		}
		c.examples = append(c.examples, ex)
	}
	// Functions first, then pieces, each group in the order of the file.
	sort.SliceStable(c.examples, func(a, b int) bool { return !c.examples[a].piece && c.examples[b].piece })
	for _, ex := range c.examples {
		if !ex.piece {
			c.funcs++
		}
	}
	if c.funcs < 2 {
		return nil, fmt.Errorf("%s needs at least 2 functions with label lines, found %d", name, c.funcs)
	}

	// Work out what each declaration refers to: other declarations in the
	// file, and imported packages.
	uses := make([]map[int]bool, len(nodes))
	pkgs := make([]map[string]bool, len(nodes))
	for i, node := range nodes {
		uses[i], pkgs[i] = map[int]bool{}, map[string]bool{}
		ast.Inspect(node, func(n ast.Node) bool {
			switch n := n.(type) {
			case *ast.SelectorExpr:
				if id, ok := n.X.(*ast.Ident); ok && id.Obj == nil && imports[id.Name] != "" {
					pkgs[i][imports[id.Name]] = true
				}
			case *ast.Ident:
				if n.Obj != nil {
					if j, ok := owner[n.Obj.Decl]; ok && j != i {
						uses[i][j] = true
					}
				}
			}
			return true
		})
	}

	// Follow those references, so each declaration knows everything it
	// needs: the helpers for their tests, the examples for their programs.
	c.needsOf, c.linesOf = make([][]int, len(nodes)), make([][]string, len(nodes))
	for d := range nodes {
		seen, lines := map[int]bool{d: true}, map[string]bool{}
		for todo := []int{d}; len(todo) > 0; {
			i := todo[len(todo)-1]
			todo = todo[:len(todo)-1]
			for line := range pkgs[i] {
				lines[line] = true
			}
			for j := range uses[i] {
				if !seen[j] {
					seen[j] = true
					todo = append(todo, j)
				}
			}
		}
		delete(seen, d)
		for j := range seen {
			c.needsOf[d] = append(c.needsOf[d], j)
		}
		sort.Ints(c.needsOf[d])
		c.linesOf[d] = sortedImports(lines)
	}
	for e := range c.examples {
		ex := &c.examples[e]
		ex.needs, ex.imports = c.needsOf[ex.decl], c.linesOf[ex.decl]
	}
	return c, nil
}

func declName(d ast.Decl) string {
	switch d := d.(type) {
	case *ast.FuncDecl:
		return d.Name.Name
	case *ast.GenDecl:
		for _, spec := range d.Specs {
			switch spec := spec.(type) {
			case *ast.ValueSpec:
				return spec.Names[0].Name
			case *ast.TypeSpec:
				return spec.Name.Name
			}
		}
	}
	return "a declaration"
}

// docLines is a comment taken apart: the text to keep in programs, and the
// values of its label, input, output, blank, piece and test lines.
type docLines struct {
	kept                                        string
	labels, input, output, blanks, piece, tests []string
}

// splitDoc separates a comment into the lines to keep in programs and the
// values of its special lines.
func splitDoc(doc string) (out docLines) {
	labels, input, output, blanks, piece := &out.labels, &out.input, &out.output, &out.blanks, &out.piece
	blank := func(line string) bool { return strings.TrimSpace(line) == "//" }
	var lines []string
	for _, line := range strings.Split(doc, "\n") {
		key, value, found := strings.Cut(strings.TrimSpace(strings.TrimPrefix(line, "//")), ":")
		value = strings.TrimSpace(value)
		switch {
		case found && key == "label":
			*labels = append(*labels, value)
		case found && key == "input":
			*input = append(*input, value)
		case found && key == "output":
			*output = append(*output, value)
		case found && key == "blank":
			*blanks = append(*blanks, value)
		case found && key == "piece":
			*piece = append(*piece, value)
		case found && key == "test":
			out.tests = append(out.tests, value)
		case blank(line) && (len(lines) == 0 || blank(lines[len(lines)-1])):
			// no blank comment lines at the start or twice in a row
		default:
			lines = append(lines, line)
		}
	}
	for len(lines) > 0 && blank(lines[len(lines)-1]) {
		lines = lines[:len(lines)-1]
	}
	out.kept = strings.Join(lines, "\n")
	return out
}

// sortedImports orders import lines by package path, as gofmt does.
func sortedImports(set map[string]bool) []string {
	path := func(line string) string { return line[strings.IndexAny(line, "\"`"):] }
	lines := make([]string, 0, len(set))
	for line := range set {
		lines = append(lines, line)
	}
	sort.Slice(lines, func(a, b int) bool { return path(lines[a]) < path(lines[b]) })
	return lines
}

// step is one thing a program does: an example, and what goes into its
// blanks.
type step struct {
	ex     int
	values []string // new source text for each blank, "" to keep its own; nil to keep all
}

// program writes a complete Go program that does the given examples in
// order, each as it is written in the examples file.
func (c *code) program(steps []int) string { return c.filled(steps, nil) }

// filled is program with blanks filled in. values[e] holds the new source
// text for each blank of example e, with "" where the blank keeps its own.
func (c *code) filled(steps []int, values map[int][]string) string {
	list := make([]step, len(steps))
	for i, e := range steps {
		list[i] = step{e, values[e]}
	}
	return c.write(list)
}

// write writes a complete Go program. Its main does the steps in order: for
// a function it has a call, and for a piece it has the piece's own lines.
// After main come the functions it calls and the helpers anything uses. A
// function that is called twice is written once, as its first step has it.
func (c *code) write(steps []step) string {
	called, others, imports := map[int]bool{}, map[int]bool{}, map[string]bool{}
	source := map[int]string{}
	var order []int
	var body strings.Builder
	for _, s := range steps {
		ex := &c.examples[s.ex]
		text := c.decls[ex.decl]
		if s.values != nil {
			text = ex.fillIn(text, s.values)
		}
		if ex.piece {
			body.WriteString(pieceLines(text))
		} else {
			body.WriteString("\t" + ex.name + "()\n")
			if !called[ex.decl] {
				called[ex.decl], source[ex.decl] = true, text
				order = append(order, ex.decl)
			}
		}
		for _, line := range ex.imports {
			imports[line] = true
		}
	}
	for _, s := range steps {
		for _, d := range c.examples[s.ex].needs {
			others[d] = !called[d]
		}
	}
	for d := range c.decls {
		if others[d] {
			order = append(order, d)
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
	b.WriteString("func main() {\n" + body.String() + "}\n")
	for _, d := range order {
		text, ok := source[d]
		if !ok {
			text = c.decls[d]
		}
		b.WriteString("\n" + text + "\n")
	}
	return b.String()
}

// pieceLines returns the lines inside a piece's function, ready for main.
func pieceLines(source string) string {
	lines := strings.Split(source, "\n")
	first := 0
	for first < len(lines) && !strings.HasPrefix(lines[first], "func ") {
		first++
	}
	if first+2 > len(lines)-1 {
		return ""
	}
	return strings.Join(lines[first+1:len(lines)-1], "\n") + "\n"
}
