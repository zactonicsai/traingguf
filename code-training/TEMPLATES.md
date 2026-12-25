# Templates for training examples

Copy a template into `examples/functions.go`, change the names and the words, and run `bash train.sh`. Training tells you if something does not compile, does not print what its `output:` lines say, or fails a `test:` line.

Every block on this page is checked: `go test` adds all of them to the shipped examples, compiles them, runs them and trains on them.

| You want | Use |
|---|---|
| A program that only prints | [1. A function that prints](#1-a-function-that-prints) |
| A calculation you can trust | [2. A helper with test lines](#2-a-helper-with-test-lines) |
| A program that asks, works something out and prints | [3. A function that asks and answers](#3-a-function-that-asks-and-answers) |
| A program with a number the request can change | [4. A function with a blank](#4-a-function-with-a-blank) |
| A new line for programs written from texts in quotes | [5. A piece](#5-a-piece) |
| A new line that takes a number from the request | [6. A piece with a number](#6-a-piece-with-a-number) |
| A new line that prints the result of a calculation | [7. A piece that prints a result](#7-a-piece-that-prints-a-result) |
| New code that asks for a number and works with it | [8. Pieces that use a typed number](#8-pieces-that-use-a-typed-number) |
| To measure what you added | [9. Test requests](#9-test-requests) |

Helpers (template 2, and the first part of templates 6 and 8) go near the top of the file, with the other declarations that have no `label:` lines. Functions go after them. Pieces go at the end.

## 1. A function that prints

The simplest example: labels, one check, a function with nothing in its brackets.

```go
// sayGoodbye prints a goodbye.
//
// label: say goodbye
// label: print a goodbye message
// label: wave the user off
// label: farewell
// output: Goodbye!
func sayGoodbye() {
	fmt.Println("Goodbye!")
}
```

- Give it four to six labels, in the words people would use to ask for it.
- `output:` is text the program must print. Training runs the program and looks for it.

The test program for it types nothing and looks for `Goodbye!`.

## 2. A helper with test lines

A helper is a function without `label:` lines. Give it inputs in its brackets and a result, and it can be checked with `test:` lines: a call, an equals sign and the result it must give.

```go
// double returns twice a whole number.
//
// test: double(4) = 8
// test: double(0) = 0
// test: double(-3) = -6
func double(n int) int {
	return 2 * n
}
```

- Write each test line the way gofmt would: one space after each comma, and one on each side of the equals sign.
- Pick inputs that could go wrong: 0, a negative number, the smallest and the largest that make sense.
- The result can be a number, a text in double quotes, or `true` or `false`.

Training runs every test line. Every program that uses `double` gets a `TestDouble` in its test program, with these three checks.

## 3. A function that asks and answers

It asks the user with a base helper (`ask` or `askNumber`), hands the answer to your tested helper and prints the result. This one uses `double` from template 2.

```go
// doubleNumber asks for a whole number and prints twice that number.
//
// label: ask for a number and print twice as much
// label: double a number
// label: make a number twice as big
// label: doubling calculator
// input: 21
// output: Twice 21 is 42
func doubleNumber() {
	number := askNumber("Type a whole number: ")
	fmt.Println("Twice", number, "is", double(number))
}
```

- `input:` is one line that training types into the program. Use one `input:` line for every answer the program waits for.
- Keep the working-out in the helper and the asking and printing here. The helper's test lines then cover the part that can be wrong.

The test program for it types 21, looks for `Twice 21 is 42`, and runs `TestDouble`.

## 4. A function with a blank

A blank is a number or a text in the code that a request can change.

```go
// printDashes prints a line of dashes.
//
// label: print a line of 20 dashes
// label: draw a row of 20 dashes
// label: make a divider 20 dashes wide
// blank: 20 min 1 max 60
// output: --------------------
func printDashes() {
	fmt.Println(strings.Repeat("-", 20))
}
```

- The blank's value must be in the code exactly once.
- Put the function's own number into the labels, where a request will carry its own.
- `min` and `max` are the smallest and largest number a request may give. Training runs the function at both.

"print a line of 30 dashes" gives the same function with 30 in it.

**Output lines and blanks.** An `output:` line is used in the test program of a request with other values only when it shows a blank's own value and has no other number in it. Then the request's value is put in its place. The line of dashes above shows no number, so it is only checked for the example as written. For `countUp`, the lines `1` and `10` are its two blanks, so "count to 20" is tested for `1` and `20`.

## 5. A piece

A piece is written straight into `main`, once for every text in double quotes in a request. It has one blank for the text.

```go
// sayTextLoud prints a text in capital letters.
//
// piece: yes
// label: shout "Hello"
// label: print "Hello" in capital letters
// label: say "Hello" loudly
// blank: "Hello"
// output: HELLO
func sayTextLoud() {
	fmt.Println(strings.ToUpper("Hello"))
}
```

- Each label has the sample text in quotes. The words outside the quotes choose the piece, so give it a word no other piece has: here "shout", "capital" and "loudly".
- A piece must be able to run twice in one `main`. Do not make a new variable with `:=` in it.

`shout "Stop" then say "Thank you"` gives a `main` with two lines.

## 6. A piece with a number

A piece can have blanks for numbers next to its text. Anything longer than one line goes into a helper with inputs, and the piece's line calls it.

```go
// sayUnderlined prints a text with a line of dashes under it.
func sayUnderlined(text string, width int) {
	fmt.Println(text)
	fmt.Println(strings.Repeat("-", width))
}

// sayTextUnderlined prints a text with a line of dashes under it. The text
// and the number of dashes come from the request.
//
// piece: yes
// label: underline "Hello" with 5 dashes
// label: print "Hello" with a line of 5 dashes
// label: say "Hello" and put 5 dashes under it
// blank: "Hello"
// blank: 5 min 1 max 60
// output: Hello
// output: -----
func sayTextUnderlined() {
	sayUnderlined("Hello", 5)
}
```

- Put the piece's own number into every label. The vote among the pieces counts how many numbers stand next to a text, so a piece with one number is not taken for a piece with two.
- The first output line shows the text blank, so it is checked for every request. The second has no blank's value in it, so it is only checked for the example as written.

`underline "Menu" with 4 dashes` writes `sayUnderlined("Menu", 4)`.

## 7. A piece that prints a result

The line calls a helper that gives back a result, and prints it. This one uses `double` from template 2.

```go
// sayTextDouble prints a text and twice a number from the request.
//
// piece: yes
// label: print "Twice:" 4 doubled
// label: say "Twice:" and double 4
// label: show "Twice:" the double of 4
// blank: "Twice:"
// blank: 4
// output: Twice:
// output: 8
func sayTextDouble() {
	fmt.Println("Twice:", double(4))
}
```

- Write the text and the result as two `output:` lines. The first shows the text blank and is checked for every request. The second is a number the helper works out, so it is only true for the example's own 4.
- If the result can be one of the inputs, as with the larger of two numbers, leave it out of the output lines. A line whose only number is a blank's value is taken to be that blank. The helper's test lines check the result.

`print "Pairs:" 6 doubled` writes `fmt.Println("Pairs:", double(6))`, and its test program has `TestDouble`.

## 8. Pieces that use a typed number

New code can also ask for a number while the program runs, and work with it. That takes a variable and two pieces: one that asks, and one that prints a result. This one uses `square` from the sample.

```go
// typedNumber holds the last whole number the user typed when a piece
// asked for one.
var typedNumber int

// askNumberText asks a question until the user types a whole number, and
// remembers it.
//
// piece: yes
// label: ask for the number "How many?"
// label: ask for a whole number with "How many?"
// label: read a number after asking "How many?"
// blank: "How many?"
// input: 6
// output: How many?
func askNumberText() {
	typedNumber = askNumber("How many?" + " ")
}

// sayNumberSquared prints a text and the square of the number the user
// typed.
//
// piece: yes
// label: say "Squared:" with the number squared
// label: print "Squared:" and the typed number squared
// label: show "Squared:" the square of the typed number
// blank: "Squared:"
// output: Squared:
func sayNumberSquared() {
	fmt.Println("Squared:", square(typedNumber))
}
```

- The variable is set with `=` and never made with `:=`, so both pieces can run twice in one `main`.
- The second piece has no number in its labels and no blank for one. Its number is typed in when the program runs. That is what tells it apart from `sayTextSquare`, which takes its number from the request.
- Its output line is the text alone. The result depends on what is typed, so it cannot be promised in an output line. The test lines of `square` check the working-out.
- Give the variable a name that no function uses for a variable of its own, such as `typedNumber`. The snippets page finds what a program needs by name.

`ask for the number "Side?" then say "Area of the square:" with the number squared` gives a `main` with two lines. Its test program types 6, looks for both texts, and has `TestSquare`.

## 9. Test requests

Add requests that are not labels to the two test files. `bash train.sh` prints a score for each file.

For functions, in `requests.txt`: the function's name, a tab, and the request.

```text
sayGoodbye	wave goodbye to the user
doubleNumber	double the number I type
printDashes	draw a row of 12 dashes
```

For new code, in `new-code.txt`: the pieces that should be written, with their values, a tab, and the request.

```text
sayTextLoud "Stop"	shout "Stop"
sayTextUnderlined "Menu" 4	underline "Menu" with 4 dashes
sayTextDouble "Pairs:" 6	print "Pairs:" 6 doubled
askNumberText "Side?", sayNumberSquared "Area:"	ask "Side?" for a number, then print "Area:" the number squared
```

When a request fails, add a label that says it in other words. Do not copy the test request into the labels: the score would go up and the model would be no better.

To see what your new words lead to, look them up after training. With all eight templates added:

```
$ bash run.sh triggers goodbye double dashes shout
word           function                  new code
goodbye        sayGoodbye 99%            -
double         doubleNumber 100%         sayTextDouble 100%
dashes         printDashes 100%          sayTextUnderlined 100%
shout          -                         sayTextLoud 99%
```

Each word should name your own function or piece, with a high percentage. `bash run.sh triggers` alone lists every word. [README.md](README.md#listing-the-trigger-words) explains the list.
