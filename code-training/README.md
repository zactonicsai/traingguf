# Code training

Trains a small model that writes simple console programs in Go, and builds a test program for each one. You give it a request in plain words. It gives you a complete program, a base `main` with the matching function added, and a second file that tests it.

```
$ bash run.sh write "ask for a name and say hello"

package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

func main() {
	greetByName()
}

// greetByName asks for a name and says hello to that person.
func greetByName() {
	name := ask("What is your name? ")
	fmt.Printf("Hello, %s!\n", name)
}
...
```

The model learns from `examples/functions.go`, which holds 26 example functions. Each one prints to the console, asks the user for input, or works something out, such as a sum, an area or a grade.

**What it is, and is not.** The model does not invent code. It picks the example function whose labels best match your request, and builds the program around it. Every program it can hand out is compiled and run during training, so what you get works. Every program also comes with a test program, so you can check it yourself. To teach it something new, add a function. [TUTORIAL.md](TUTORIAL.md) explains how full-size models learn to write code they have never seen.

**Upgrades.** Each one is explained below.

- [Word families](#word-families): "counting" counts as "count", and "flip" as "reverse". Small joining words such as "a" and "the" do not vote.
- [Blanks](#blanks-numbers-and-text-from-the-request): `"count to 20 from 5"` puts 5 and 20 into the counting function. The word in front of each number says where it goes.
- [New code](#new-code-for-text-in-quotes): `say "Hi" then ask "Your name?"` gives a program that is not stored anywhere. It is written from your texts, one line each.
- [Numbers in new code](#numbers-in-new-code): `say "Hi" 3 times` is written as `sayTimes("Hi", 3)`, a call to a helper function with two inputs. Both values come from your request. [Teach it a new line](#teach-it-a-new-line) shows how to add a line of your own, with training data only.
- [Math functions and test lines](#math-functions-and-test-lines): 14 functions that work something out, built on 17 helpers. Each helper carries its own checks, such as `area(3, 4) = 12`, and training runs them.
- [Results in new code](#results-in-new-code): `show "Area:" the area of 6 by 4` is written as `fmt.Println("Area:", area(6, 4))`. The numbers come from your request, and the helper works out the result.
- [A test program for every program](#a-test-program-for-every-program): `bash run.sh build "find the area of a rectangle"` writes `main.go` and `main_test.go`, and runs the tests.
- [The trigger words](#listing-the-trigger-words): `bash run.sh triggers` lists every word the model reacts to, and the function or line of new code that word leads to.

To add examples of your own, start from the sample templates in [TEMPLATES.md](TEMPLATES.md).

New to all of this? Open [`tutorial.html`](../tutorial.html) in the folder above. It explains code training for beginners, with live demos, a lab for tuning labels, and a quiz.

## Quick start

Open a terminal in this folder (`code-training`).

| Step | Mac / Linux | Windows |
|---|---|---|
| 1. Check Go, build, test | `bash setup.sh` | `setup.bat` |
| 2. Train | `bash train.sh` | `train.bat` |
| 3. Write, test and run a program | `bash run.sh "ask for a name and say hello"` | `run.bat "ask for a name and say hello"` |
| Or: write a program and its tests, and run the tests | `bash run.sh build "find the area of a rectangle"` | `run.bat build "find the area of a rectangle"` |
| 4. Load it into Ollama (optional) | `bash ollama-setup.sh` | `ollama-setup.bat` |

In PowerShell, put `.\` in front, as in `.\setup.bat`.

You need Go 1.21 or later. If it is missing, setup runs the main setup in the folder above, which can install it. Ollama is only needed for step 4.

Step 1 compiles and runs every example program and the project's own tests. On a 2-core machine that took a little over a minute the first time and about half a minute after that.

## What training does

```
$ bash train.sh
26 example functions and 18 pieces, 210 labels, 51 blanks, 63 test lines
146 word families, known in 547 spellings
checking 91 programs: compiling...
checking 63 test lines of 17 helper functions: running them...
checking 91 programs: running each with its input...
every program compiles and passes its input/output check
every function with blanks also runs with its smallest and largest values
the pieces also run together in one main, each of them twice
every helper function gives the results its test lines say
training accuracy: 210 of 210 labels pick their own example
wrote code-model.gguf
...
score: 162 of 166 requests get the expected function (98%)
...
new code: 126 of 128 requests get the expected pieces (98%)
```

1. Reads the functions and the pieces, with their labels and blanks, and the helpers, with their test lines, from `examples/functions.go`.
2. Groups the words of the labels into word families, using the spelling rules and `examples/families.txt`. Joining words and numbers are left out.
3. Builds the program for every function and every piece, compiles it, and runs it with its `input:` lines. Training stops if any program fails to compile, crashes, or does not print its `output:` lines.
4. Builds two more programs for each example that has blanks, one with every number at its smallest and one with every number at its largest, and runs those too. The output lines that are used again in test programs must be printed there as well.
5. Builds one program with all the pieces in one `main`, each of them twice, and runs it. That makes 91 programs from 44 examples.
6. Runs every `test:` line of the helpers. Training stops if a helper gives another result than its line says.
7. Learns which word families point to which function, and, in a second small vote, which point to which piece.
8. Writes `code-model.gguf`.
9. Scores the model on `requests.txt`, a list of requests it was not trained on, and the writer on `new-code.txt`. [Measuring it](#measuring-it) says which requests it misses. One of them is left wrong on purpose: [Teach it a new line](#teach-it-a-new-line) uses it as an exercise.

On a 2-core machine with no graphics card it took about 30 seconds the first time and about 11 seconds after that.

## Using it

On Windows, use `run.bat` in place of `bash run.sh`.

```
bash run.sh "count to ten"                         # write the program and its tests, save both, test, run
bash run.sh build "count to ten"                   # the same, but stop after the tests
bash run.sh write "count to ten" > count.go        # only write the program
bash run.sh tests "count to ten"                   # only write its test program
bash run.sh                                        # chat: describe a program, see it, test it, run it
bash run.sh triggers                               # every trigger word and what it leads to
```

`run.sh` saves the program as `generated/main.go` and its test program as `generated/main_test.go`. It runs the tests, and then the program. [A test program for every program](#a-test-program-for-every-program) explains the second file. `run.sh` also shows which function matched and how sure the match is:

```
"count to ten" -> countUp, 100% match (next closest: countDown, 0%)
  blanks: 1 kept, 10 kept
```

### Blanks: numbers and text from the request

Five of the sample functions have blanks: values that a request can change.

```
bash run.sh "count to 20"
bash run.sh "count to 20 from 5"
bash run.sh "draw a triangle 8 rows tall"
bash run.sh write 'show a greeting "Good morning"'
```

The second line under the match shows what went where:

```
"count to 20 from 5" -> countUp, 97% match (next closest: countDown, 3%)
  blanks: 1 -> 5, 10 -> 20
```

The rules:

- A number goes in when it is written in digits. `20` works, `twenty` does not.
- **The word in front of a number says where it goes.** The labels of `countUp` say "count from 1 to 10", so the trainer knows that the first blank follows "from" and the second follows "to". "count to 20 from 5" and "count from 5 to 20" give the same program, and "count from 5" changes only the start.
- A number with no such word in front of it goes in from the back: it fills the last blank that is still free.
- Text goes in when it is inside double quotes and the function has a blank for text. Words inside the quotes are not used to choose the function.
- A request with more numbers than the function has blanks is refused. Guessing which ones you meant would give a wrong program without a warning.
- A number with a minus sign, a point or a comma in it, such as `-5`, `3.14` or `1,000`, is refused. A blank takes a whole number in digits, so the minus sign would be lost and the other two would arrive as two numbers.
- Every number blank has a smallest and a largest value. A number outside them is refused.
- A function with no blanks ignores numbers. "is 7 odd" still gives the program that asks for a number. If such a request has text in quotes, the program says that the text was not used.
- Numbers fill blanks, and that is all they do. They have no vote in choosing the function: the 10 in the label "count from 1 to 10" shows where your number goes, and it must not make every request with a 10 in it look like counting.

```
$ bash run.sh write "count from 1 to 10 by 2"
error: countUp has 2 blanks for numbers, but the request has 3 numbers (1, 10, 2); leave only what should go into the program

$ bash run.sh write "triangle with 500 rows"
error: printTriangle takes a number from 1 to 40 where it has 5; 500 is outside that
```

The model only chooses the function. Filling a blank is ordinary program code that runs after the choice. That matters for [Ollama and llama.cpp](#use-it-in-ollama), which run the model file and nothing else.

### New code for text in quotes

Put texts in double quotes and say what to do with each one. The program then writes code that is not stored anywhere: one line in `main` for every text, in your order.

```
$ bash run.sh write 'say "Welcome to the quiz" then ask "What is your name?" then say "Nice to meet you," with the answer'
"say \"Welcome to the quiz\" then ask \"What is your name?\" then say \"Nice to meet you,\" with the answer" -> new code, one piece for each text: sayText "Welcome to the quiz", askText "What is your name?", sayAnswer "Nice to meet you,"
...
func main() {
	fmt.Println("Welcome to the quiz")
	answer = ask("What is your name?" + " ")
	fmt.Println("Nice to meet you,", answer)
}
...
```

The lines come from [pieces](#pieces) in the examples file. The sample has eighteen. These are the first seven. Three of them take a text and nothing else:

| Piece | What its line does | Words that choose it |
|---|---|---|
| `sayText` | Prints the text | say, print, show, display, write, tell, echo |
| `askText` | Asks the text as a question, waits for a typed line, and remembers it as the answer | ask, prompt, question |
| `sayAnswer` | Prints the text, followed by the last answer | say or print, together with "the answer" |
| `sayTextTimes` | Prints the text a number of times | a number and "times" |
| `sayTextCounted` | Prints the text a number of times, with the count in front of each line | "count" or "number each line", with a number and "times" |
| `sayTextNumber` | Prints the text, followed by a number | a number without "times" |
| `sayAnswerTimes` | Prints the text and the last answer, a number of times | "the answer", a number and "times" |

The last four also take a number. [Numbers in new code](#numbers-in-new-code) shows them. Eleven more pieces print the result of a calculation: see [Results in new code](#results-in-new-code).

How a request is read:

- **The words around a text choose its piece**, so the order of your words matters. In `ask "Name?" and say "Hi," with the answer`, "ask" belongs to the first text and "say ... with the answer" to the second.
- A text with no telling word of its own gets the same piece as the text before it: `print "Roses are red" and "Violets are blue"` prints both.
- Use "then", "and" or a comma between the texts. Words after a text count for that text up to the next one of those.
- "The answer" is always the last answer. To use two answers, say each one back right after its question: `ask "Name?" then say "Hello," with the answer then ask "Town?" then say "Nice place:" with the answer`.
- A text can be 60 characters long.
- Only your pieces can be written. A request for a line of code that no piece has, such as a square root, needs a new piece or a stored function.

When is new code written, and when is a function chosen? New code is written when the request has text in quotes, a word outside the quotes is a word of the pieces, and no word outside the quotes points to a stored function alone. A number never decides this. `reverse "hello"` goes to the chooser, because "reverse" belongs to `reverseText`:

```
"reverse \"hello\"" -> reverseText, 95% match (next closest: countDown, 5%)
  the text in quotes was not used, because reverseText has no blank for text
```

New code and stored functions can share a program. Give them as separate requests:

```
bash run.sh 'say "Ready?"' "count to 3" 'say "Done"'
```

On Windows, quoting text inside a command is awkward. Start the chat with `run.bat` and type the request there.

### Numbers in new code

Put a number next to a text, and say what it is for. The number goes into the line that is written.

```
$ bash run.sh write 'say "Hi" 3 times'
"say \"Hi\" 3 times" -> new code, one piece for each text: sayTextTimes "Hi" 3
package main

import "fmt"

func main() {
	sayTimes("Hi", 3)
}

// sayTimes prints a text a number of times. It has two inputs: the text,
// and how many times to print it.
func sayTimes(text string, times int) {
	for count := 1; count <= times; count++ {
		fmt.Println(text)
	}
}
```

The line in `main` is the new code: a call with two inputs, and both come from your request. `sayTimes` is a helper from the training file. Its inputs are named in its brackets: `text string` is a text and `times int` is a whole number. The call hands it "Hi" and 3, in that order. The helper is added to the program because the new line calls it.

| Request | Written into `main` | The program prints |
|---|---|---|
| `say "Hi" 3 times` | `sayTimes("Hi", 3)` | Hi, three times |
| `count "sheep" 4 times` | `sayCounted("sheep", 4)` | 1 sheep, 2 sheep, 3 sheep, 4 sheep |
| `print "Total:" 5` | `fmt.Println("Total:", 5)` | Total: 5 |
| `ask "Your name?" then say "Hello," with the answer 2 times` | `answer = ask("Your name?" + " ")` and `sayTimes("Hello,"+" "+answer, 2)` | The question. After you type Ada: Hello, Ada, twice |

`sayCounted` uses the count in what it writes: its loop prints the count in front of the text. In the last row, the first input of `sayTimes` is put together from your text and the typed answer.

How a number is read:

- **A number belongs to the text it stands next to**, the same way the words do. `say "A" 2 times and "B" 5 times` writes `sayTimes("A", 2)` and `sayTimes("B", 5)`.
- A text that brings only a number of its own is written like the text before it, with its own number: `print "Total:" 5 and "Count:" 7` writes two lines of the same kind.
- A text with nothing of its own is written just like the text before it, number and all: `print "A" 3 times and "B"` prints both three times. In `say "A" and "B" 3 times`, "say" belongs to A and "3 times" to B, so A is printed once and B three times.
- The vote among the pieces does not see which number stands next to a text. It sees how many numbers there are. `3 times` and `50 times` choose the same piece, and the number then goes into that piece's blank. `2 plus 3` has two numbers, so it looks for a piece with two blanks for numbers.
- `1 time` and `one time` are read like `1 times`.
- A number is a whole number in digits, from 0 up. Next to a text, the numbers two to ten can also be written as words: `say "Hi" three times`. A larger number in words is not read: `say "Hi" twelve times` keeps the piece's own 3, and the first line shows that as `sayTextTimes "Hi" (3 kept)`.

What is refused, here and for the stored functions:

```
$ bash run.sh write 'print "Sum:" 2 plus 3 plus 4'
error: sayTextSum takes 2 numbers, but the words around "Sum:" have 3 (2, 3, 4). Leave only the numbers for that text. If one is for a stored function, such as counting, ask for that in a request of its own

$ bash run.sh write 'print "Temp:" -5'
error: the request has the number -5, which cannot go into a program here: write whole numbers from 0 up, in digits only, such as 5 or 1000

$ bash run.sh write 'say "Hi" 5000 times'
error: sayTextTimes takes a number from 1 to 1000 where it has 3; 5000 is outside that
```

`-5`, `3.14` and `1,000` are refused because a blank takes digits only: the minus sign would be lost, and the other two would arrive as two numbers. A number for a piece that has no blank for one is refused too.

What it gets wrong without a message:

- The pieces are chosen by a word vote, like the functions, and a vote always picks the closest one. `ask "Name?" 3 times` writes `sayTimes("Name?", 3)`. It prints the question three times and asks nothing, because no piece asks three times. Read the first line: it names every piece.
- One word that only the stored functions know sends the whole request to the chooser. `repeat the text "Clap" 12 times` gets the times table, because of the word "text". [Teach it a new line](#teach-it-a-new-line) fixes that one with a single label.
- "twice" and "once" are not numbers to it.
- Two numbers and the word "times" look like a product. `say "Hi" 2 3 times` writes `fmt.Println("Hi", multiply(2, 3))`.
- The word in front of a number decides its blank, and that can turn two numbers around. `show "Bytes:" and the power 2 to 10` writes `power(10, 2)`, because in the labels "power" stands in front of the second number. `2 to the power of 10` is written the right way round. This one is in `new-code.txt` as a known miss.

A wrong piece still gets a test program, and that test passes: it checks the program that was written, not the one you meant. So read the first line.

### Results in new code

A piece's line can call a helper that gives back a result, and print it. Eleven pieces in the sample do.

```
$ bash run.sh 'show "Area:" the area of 6 by 4'
"show \"Area:\" the area of 6 by 4" -> new code, one piece for each text: sayTextArea "Area:" 6 4
package main

import "fmt"

func main() {
	fmt.Println("Area:", area(6, 4))
}

// area returns the area of a rectangle.
func area(width, height int) int {
	return width * height
}

--- saved as generated/main.go and generated/main_test.go ---
--- its tests pass: TestProgram, TestArea ---
--- running it now ---
Area: 24
```

The line in `main` is new: a call of `area` with your two numbers as its inputs. `area` itself comes from the training file, where it has test lines of its own.

| Request | Written into `main` | The program prints |
|---|---|---|
| `print "Sum:" 2 plus 3` | `fmt.Println("Sum:", add(2, 3))` | Sum: 5 |
| `say "Left:" 10 minus 3` | `fmt.Println("Left:", subtract(10, 3))` | Left: 7 |
| `print "Product:" 4 x 5` | `fmt.Println("Product:", multiply(4, 5))` | Product: 20 |
| `print "Each:" 20 divided by 4` | `fmt.Println("Each:", divide(20, 4))` | Each: 5 |
| `print "Square:" 7 squared` | `fmt.Println("Square:", square(7))` | Square: 49 |
| `print "Power:" 2 to the power of 10` | `fmt.Println("Power:", power(2, 10))` | Power: 1024 |
| `print "Ways:" the factorial of 5` | `fmt.Println("Ways:", factorial(5))` | Ways: 120 |
| `show "Area:" the area of 6 by 4` | `fmt.Println("Area:", area(6, 4))` | Area: 24 |
| `print "Biggest:" the largest of 3 and 9` | `fmt.Println("Biggest:", largest(3, 9))` | Biggest: 9 |
| `print "Average:" of 4 8 and 9` | `fmt.Println("Average:", average(4, 8, 9))` | Average: 7 |
| `print "Tip:" 20 percent of 50` | `fmt.Println("Tip:", percentOf(20, 50))` | Tip: 10 |

They mix with the other pieces: `ask "Your name?" then say "Hello," with the answer 2 times and print "Score:" 7 squared` gives a `main` with three lines.

Every number blank has a range, and a number outside it is refused. That is how dividing by 0 is stopped:

```
$ bash run.sh write 'print "Each:" 20 divided by 0'
error: sayTextQuotient takes a number from 1 to 1000 where it has 4; 0 is outside that
```

The ranges also keep results from growing past what a whole number can hold: `power` takes 0 to 10 for both numbers, and `factorial` takes 0 to 20.

### A test program for every program

Every program the builder writes gets a second file: `main_test.go`, next to `main.go`. Go's own test tool runs it.

```
$ bash run.sh build "find the area of a rectangle"
"find the area of a rectangle" -> rectangleArea, 100% match (next closest: findLargest, 0%)

--- saved as generated/main.go and generated/main_test.go ---
--- its tests pass: TestProgram, TestArea, TestPerimeter ---
```

The file holds two kinds of tests. Both come from the training data.

| Test | What it does | Where it comes from |
|---|---|---|
| `TestProgram` | Builds the program, types lines into it and looks for lines in what it prints, in order | The `input:` and `output:` lines of the examples the program is made of |
| `TestArea`, `TestPerimeter` and so on | Calls a helper and compares the result | The `test:` lines of every helper the program uses |

For this request, `TestProgram` types 3 and 4 and looks for `Area: 12` and `Perimeter: 14`. `bash run.sh tests "find the area of a rectangle"` prints the file. Its two main parts:

```go
func TestProgram(t *testing.T) {
	// The lines typed into the program, and the lines it must then print.
	typed := []string{
		"3",
		"4",
	}
	want := []string{
		"Area: 12",
		"Perimeter: 14",
	}
	...
}

// TestArea checks area with the examples from the training data.
func TestArea(t *testing.T) {
	if got := area(3, 4); got != 12 {
		t.Errorf("area(3, 4) = %v, want 12", got)
	}
	...
}
```

| Command | What happens |
|---|---|
| `bash run.sh "request"` | Prints the program, saves both files, runs the tests, runs the program |
| `bash run.sh build "request"` | Saves both files and runs the tests. Nothing waits for you to type |
| `bash run.sh write "request"` | Prints the program |
| `bash run.sh tests "request"` | Prints the test program |

To run the tests again later, go into the `generated` folder and type `go test`.

**When a request changes a blank.** The output lines of an example are true for the example as it is written. A request that puts its own values into the blanks changes what the program prints. So the test program keeps an output line only when it shows at least one of the blanks' own values and every number in it is one of those values. Your values are then put in their place.

| Request | Output lines of the example | What the test looks for |
|---|---|---|
| `count to 20` | `1` and `10` | `1` and `20` |
| `say "Hi" 3 times` | `Hello`, three times | `Hi`. Equal lines in a row are looked for once |
| `add up the numbers from 1 to 50` | `from 1 to 100` and `add up to 5050` | `from 1 to 50` |
| `show "Area:" the area of 6 by 4` | `Area:` and `12` | `Area:` |
| `draw a triangle 8 rows tall` | `*` and `*****` | Nothing. Neither line shows the 5, so the test only checks that the program runs to its end |

The 5050 and the 12 are numbers the program works out. They are only true for the example's own numbers, so they are left out. A line that shows none of the blanks' values is left out as well, which is why the triangle gets the weakest test of the five. The test lines of `sumBetween` and `area` cover the working-out. [Output lines and blanks](#output-lines-and-blanks) has the rules for writing such lines.

**A test that fails.** A failed test stops the run before the program is started.

```
$ bash run.sh build "count from 10 to 1"
"count from 10 to 1" -> countUp, 97% match (next closest: countDown, 3%)
  blanks: 1 -> 10, 10 -> 1

--- saved as generated/main.go and generated/main_test.go ---
--- a test FAILED, so the program was not run ---
--- FAIL: TestProgram (0.22s)
    main_test.go:42: the program should print "10", but it printed:
FAIL
FAIL	generated	0.222s
FAIL
error: the test program found a problem. generated/main_test.go shows what it expected
```

The request put the 10 where the count starts and the 1 where it ends. That program counts up from 10 to 1, so it prints nothing. Before test programs it was handed over without a word. Ask for "count down from 10 to 1" instead: the sample has a function for that.

**What a passing test tells you.** It tells you that the program does what the training data says. Three things it does not tell you:

- That the right function was picked. If the vote picks the wrong function, that program still passes its own tests. Read the match line.
- That every number works. A test line checks a few inputs, and the check of a blank covers the two ends of its range.
- That your own result is right. For new code with your numbers, `TestProgram` looks for your text. The number next to it is covered by the helper's test lines, which use the example's numbers.

### Looking up word families

```
bash run.sh words flipping times      # which family is each word in?
bash run.sh words                     # every family the model knows
```

```
reverse        backward backwarded backwarding backwards flip flipped flipping flips reversed reverses reversing
               used by: the functions
multiply       multiplication multiplicationed multiplicationing multiplications multiplied multiplies multiplying times
               used by: the functions and the pieces
```

Every spelling in a family shares the same points. See [Word families](#word-families) below for where they come from.

The second line says which vote uses the word: the one among the functions, the one among the [pieces](#pieces), or both. It explains where a request with text in quotes goes. A word that only the functions use keeps the request with the chooser, so no new code is written. "times" is listed under "multiply" because `families.txt` puts those words in one family. The pieces know it through that family too, from their labels with "3 times".

### Listing the trigger words

A trigger word is a word the model reacts to. This command lists every one of them under the function it leads to:

```
$ bash run.sh triggers
Trigger words: every word the model reacts to, and what it leads to.

Functions. A request with one of these words alone gets the function the
word is listed under. The percentage says how sure the model is with that
word alone. In a longer request every known word votes, so a word can be
outvoted by the others.

sayHello: prints a greeting
  hello           99%  helloed helloes helloing hi
  world           85%  worlded worlding worlds
  message         81%  messaged messages messaging
...
checkPrime: asks for a whole number and says whether it is a prime number
  prime          100%  primed primes priming
  checker         24%  checkered checkering checkers
...
146 trigger words in 547 spellings, for 26 functions.

No trigger: a an the of to and for in on it is me my i that this with at by
            from as be are then
These joining words never vote. A number does not vote either: it fills a
blank. A punctuation mark or a symbol is a word of its own.
...
```

How to read it:

- **The heading** is the result: a function, and the first sentence of its comment in `functions.go`.
- **The word** in front is the name of a [word family](#word-families). **The words behind the percentage** are the family's other spellings, and they lead to the same place. Many of them are made by spelling rules and are not real words, such as "helloed".
- **The percentage** is how sure the model is when that word is the only word of the request that it knows. `bash run.sh write prime` picks `checkPrime` and prints the same number as its match.
- **A high percentage** means the word belongs to that function alone. **A low one** means other functions share the word, and any other known word can outvote it. "checker" alone gets `checkPrime` at 24%, and "a checker for even numbers" gets `checkEvenOrOdd`.
- The words after **No trigger** never vote. A number does not vote either. It goes into a [blank](#blanks-numbers-and-text-from-the-request).

The list for the sample is 347 lines long. To keep it in a file: `bash run.sh triggers > triggers.txt`.

The second half of the list is for [new code](#new-code-for-text-in-quotes). It has the words that choose a [piece](#pieces) for a text in quotes:

```
sayTextNumber: prints a text followed by a number from the request
  (1 number)      97%
  value           59%  valued values valuing
  followed        46%

sayAnswerTimes: prints a text and the last answer the user typed, a number of
times
  (no single word leads here. The surest pair: answer + multiply, 97%)
```

- `(1 number)` is not a word to type. It stands for one number next to the text. The vote among the pieces counts the numbers, and that count votes like a word. It never works alone: a request for new code needs at least one word of this second list.
- A piece that **no single word leads to** shows the two words that are surest together. "times" is a spelling of "multiply", so `say "You said:" with the answer 3 times` gets this piece.
- Around a text in quotes, use words of the second list only. A word that is only in the first list hands the whole request to the functions: `hello "Hi"` gets `sayHello`, with "Hi" in its blank.

**Look words up.** Put words, or a whole request, after the command. Each word is shown with what it leads to on its own: among the functions, and in new code.

```
$ bash run.sh triggers 'say "Hi" 3 times'
word           function                  new code
say            sayHello 29%              sayText 97%
"Hi"           (a text in quotes: it fills a blank and never votes)
3              (a number: it fills a blank, and next to a text the numbers are counted)
times          printTimesTable 100%      sayTextTimes 60%
```

A dash means the word is not known there. The look-up is the quick way to see why a request went wrong:

```
$ bash run.sh triggers what is 100 minus 1
word           function                  new code
what           showDateAndTime 71%       sayAnswer 38%
is             (a joining word: it never votes)
100            (a number: it fills a blank, and next to a text the numbers are counted)
minus          -                         sayTextDifference 100%
1              (a number: it fills a blank, and next to a text the numbers are counted)
```

"minus" has a dash under function, because no label of a function has that word. "what" is the only word that votes, so the request gets the clock.

**In the chat**, type `triggers` for the list, or `triggers` and some words to look them up. On Windows that is the easy way to look up a request with quotes in it.

**On the snippets page**, *List the trigger words* shows the same list for the examples in the page, before you train.

**What the list does not tell you.** It shows each word alone, and a request is a vote of several words. `bash run.sh write` with the whole request shows what the words get together. So the list shows the cause of a wrong answer, and it does not show the cure. In a test, the label `one number minus another` was added to `subtractTwoNumbers`. "minus" then led to subtracting at 76%, and "what is 100 minus 1" still got the clock, 36% to 23%, because "what" kept pulling. A second label, `what is one number minus another`, fixed that request and broke another one: the score on `requests.txt` fell from 162 to 161 of 166. After a change to the labels, run `bash train.sh`, which trains and prints the score, and then read the list again.

### Several functions in one program

Give one request per function. `main` calls them in that order.

```
bash run.sh "ask for a name and say hello" "add two numbers" "what time is it"
```

### When it does not know

If none of the words in a request appear in the labels, it says so and writes nothing. If only some words are known, it still picks the closest function, so read the match line. A low percentage means it is guessing. `bash run.sh triggers` lists the words it does know.

## The training file

`examples/functions.go` is ordinary Go, so your editor can check and format it. A function becomes an example when its comment has `label:` lines.

```go
// addTwoNumbers asks for two whole numbers and prints their sum.
//
// label: ask for two numbers and print their sum
// label: add two numbers typed by the user
// label: read two numbers and show the total
// input: 3
// input: 4
// output: 3 + 4 = 7
func addTwoNumbers() {
	first := askNumber("First number: ")
	second := askNumber("Second number: ")
	fmt.Printf("%d + %d = %d\n", first, second, first+second)
}
```

| Line | Meaning |
|---|---|
| `// label:` | A request that should produce this function. Give each function four to six. |
| `// blank:` | A number or a piece of text in the code that a request can change. Optional. |
| `// piece: yes` | Makes the example a piece for writing new code. Optional. See [Pieces](#pieces). |
| `// input:` | One line that training types into the program. Use one `input:` line per typed line. |
| `// output:` | Text the program must then print. Several `output:` lines must appear in that order. |
| `// test:` | On a helper only: a call and the result it must give, such as `area(3, 4) = 12`. See [Math functions and test lines](#math-functions-and-test-lines). |
| The rest of the comment | Stays above the function in the programs. |

Rules for an example function:

- Write it as `func name()`, with nothing in the brackets and no result. `main` calls it that way.
- It asks the user for what it needs, using the base helpers.
- One label can only belong to one function.

A base helper is different. It has no labels, and it may have inputs in its brackets and give back a result. A [piece](#pieces) can call it with values from a request.

[TEMPLATES.md](TEMPLATES.md) has a ready example of each kind to copy: a function, a helper with test lines, a function with a blank, and four kinds of pieces.

Your editor may mark the functions as unused. That is expected: the trainer copies them into programs.

### Blank lines

```go
// countUp prints the whole numbers from a first number up to a last
// number, one per line.
//
// label: count from 1 to 10
// label: count to ten
// blank: 1
// blank: 10
// output: 1
// output: 10
func countUp() {
	for number := 1; number <= 10; number++ {
		fmt.Println(number)
	}
}
```

| Blank line | Meaning |
|---|---|
| `// blank: 10` | The number 10 in the code can be replaced by a number from 0 to 1000. |
| `// blank: 5 min 1 max 40` | The same, with your own smallest and largest number. `max` can be 1000000 at most. |
| `// blank: "Hello, world!"` | That text in the code can be replaced by quoted text of up to 60 characters. |

Rules for a blank:

- The value must be in the function's code exactly once. If the code needs it twice, put it in a variable.
- Write the function's own numbers into a label, as in "count from 1 to 10". The trainer learns from it which word stands in front of each blank, and uses that to place the numbers of a request.
- List the blanks in the order people say them. Numbers that have no telling word in front of them fill the blanks from the back.
- Mark a blank only where a value in a request can mean one thing. In "show the 5 times table up to 12", is 5 the table or the last row? That is why `printTimesTable` has no blank and asks for its number when it runs.
- Do not use a text blank as a `Printf` format. Training fills text blanks with a percent sign, quote marks and a backslash, and refuses the function if that breaks it.

Training runs each function with its blanks at both ends of their range, so a function that only works for its own value is caught. If `countUp` divided 100 by each number, for example, training would stop like this:

```
error: countUp with its blanks set to 0 and 0 stopped with an error (exit status 2). It printed:
panic: runtime error: integer divide by zero
```

That checks the two ends, not every number in between.

### Math functions and test lines

Fourteen of the sample functions work something out. Each asks for its numbers when it runs, except the two that count, which have blanks.

| Function | A request that picks it | Helpers it uses |
|---|---|---|
| `subtractTwoNumbers` | take one number away from another | `subtract` |
| `multiplyTwoNumbers` | multiply two numbers | `multiply` |
| `divideTwoNumbers` | share 20 sweets between 4 | `divide`, `remainder` |
| `findLargest` | the largest of three numbers | `largest` |
| `averageOfThree` | average of three numbers | `average` |
| `rectangleArea` | find the area of a rectangle | `area`, `perimeter` |
| `squareNumber` | what is 12 squared | `square` |
| `factorialOf` | factorial | `factorial` |
| `checkPrime` | is 97 a prime number | `isPrime` |
| `countDown` | count down from 10 to 1 | none. It has two blanks |
| `changeDue` | how much change do I get | `subtract` |
| `gradeLetter` | what grade is 85 | `letterGrade` |
| `checkLeapYear` | is 2024 a leap year | `isLeapYear` |
| `sumUpTo` | add up the numbers from 1 to 50 | `sumBetween`. It has two blanks |

In "what is 12 squared" the 12 is not used: `squareNumber` has no blank, so it asks for its number when it runs. To put your own number into the code, ask for new code: `print "Square:" 12 squared`.

The working-out sits in helpers that give back a result. Such a helper can carry its own checks, on `test:` lines:

```go
// area returns the area of a rectangle.
//
// test: area(3, 4) = 12
// test: area(5, 1) = 5
// test: area(0, 9) = 0
func area(width, height int) int {
	return width * height
}
```

Rules for a test line:

- It is a call of the helper, an equals sign and the result. The result can be a number, a text in double quotes, or `true` or `false`.
- Write it the way gofmt spaces Go code: one space after each comma, and one on each side of the equals sign. Training shows the spelling it wants if you slip.
- It belongs on a helper that gives back exactly one result. A function with labels is checked by its `input:` and `output:` lines.
- Pick inputs that could go wrong: 0, a number below zero, two equal numbers, the smallest and the largest that make sense.

Training runs every test line and stops when a result is different:

```
error: a helper function does not give the result its test line says:
  area(3, 4) = 7, want 12
  area(5, 1) = 6, want 5
  area(0, 9) = 9, want 0
Fix the function, or the test line, in the examples file
```

The test lines are used a second time. Every program that uses the helper gets them as a test in its [test program](#a-test-program-for-every-program): `TestArea` for `area`.

Keep the working-out in a helper and the asking and printing in the function. The part that can be wrong then has a check of its own, and a piece can use the same helper.

### Output lines and blanks

An `output:` line does two jobs. Training looks for it when it runs the example. The test program of a request looks for it too, and there the blanks may hold other values. So an output line is used for a request with other values only when:

- it shows at least one of the blanks' own values, and
- every number in it is one of those values.

`countUp` has the lines `1` and `10`, and both are its blanks. "count from 5 to 20" is tested for `5` and `20`. A line with a number that the function works out, such as `add up to 5050`, is only checked for the example as written.

How to write output lines for an example with blanks:

- The first or the last line the function prints is a good choice, when it is one of the blanks.
- For a piece that prints a text and a result, write two lines: the text, then the result. The text is checked for every request. The result is only true for the example's own numbers.
- If a result can be one of the inputs, leave it out. The larger of 3 and 9 is 9. A line `9` would be taken for the blank, and a request for the larger of 7 and 2 would then be tested for a 2, so a correct program would fail its test. `sayTextLargest` has no such line for that reason. The test lines of `largest` check the result.

Training runs every example with all its numbers at their smallest, then at their largest, and stops if a line that is kept is not printed:

```
error: countAndTell with its blanks set to 0 and 0 should print "That was 0 numbers", but it printed:
0
That was 1 numbers

An output line that shows a blank's own value, and no other number, is used for every value a request can put into the blank. Make it true for these values too: change the line (the first or the last line the function prints works well), narrow the min and max of the blank, or take the line out
```

That example printed "That was 10 numbers" for a count from 1 to 10. The 10 looked like the blank, but it was the number of lines. This check catches a line that is only true for the example's own numbers. It does not catch the larger-of-two case above: with both numbers the same, the larger one is that number.

### Pieces

A piece is an example that is never handed back as a function. Its lines are written straight into `main`, once for every text in quotes.

```go
// askText asks a question, waits for the user to type a line, and remembers
// it as the answer.
//
// piece: yes
// label: ask "What is your name?"
// label: ask the user "What is your name?"
// label: prompt the user with "What is your name?"
// blank: "What is your name?"
// input: Ada
// output: What is your name?
func askText() {
	answer = ask("What is your name?" + " ")
}
```

Rules for a piece:

- It has exactly one blank for text. It can have blanks for numbers as well.
- Each label has a sample text in quotes where a request will carry its own. The words outside the quotes are what the piece learns from, so give each piece words the other pieces do not have.
- A piece with number blanks has its own numbers in every label, as in `say "Hello" 3 times` or `print "Sum:" 2 plus 3`. The vote among the pieces sees how many numbers stand next to a text, not which, so that one 3 stands for all numbers, and a piece with two numbers is not taken for a piece with one. A number in the label of a piece that has no number blank is refused.
- Its line can call a base helper and hand it the text and the numbers. Put anything that takes more than one line, such as a loop, into the helper. A helper that gives back a result can be printed by the line: `fmt.Println("Area:", area(3, 4))`.
- It must be able to run twice in a row in the same `main`. Set a variable that a helper declares (`answer = ...`) instead of making a new one (`answer := ...`). Training runs all the pieces together, each of them twice, and stops if that fails.
- The pieces have a small vote of their own, trained the same way as the chooser. `bash run.sh words` lists its words at the end.

You still need at least two ordinary functions, however many pieces there are.

A piece with a number, from the sample:

```go
// sayTextTimes prints a text a number of times. Its line is a call with two
// inputs, and both come from the request.
//
// piece: yes
// label: say "Hello" 3 times
// label: repeat "Hello" 3 times
// label: "Hello" 3 times
// blank: "Hello"
// blank: 3 min 1
// output: Hello
// output: Hello
// output: Hello
func sayTextTimes() {
	sayTimes("Hello", 3)
}
```

### Teach it a new line

The program has no rule for "3 times" or for "count". What a request can write is decided by the examples. To teach it a new kind of line, you add training data: a helper if the line needs one, a piece, and a few test requests. Here is a line of dashes under a text.

**1. Write the helper.** Put it with the other base helpers in `examples/functions.go`. Give it inputs in its brackets, a comment, and no `label:` lines.

```go
// sayUnderlined prints a text with a line of dashes under it.
func sayUnderlined(text string, width int) {
	fmt.Println(text)
	fmt.Println(strings.Repeat("-", width))
}
```

**2. Write the piece.** Its one line calls the helper with a sample text and a sample number. Mark both as blanks, and put both into every label.

```go
// sayTextUnderlined prints a text with a line of dashes under it.
//
// piece: yes
// label: underline "Hello" with 5 dashes
// label: print "Hello" with a line of 5 dashes
// blank: "Hello"
// blank: 5 min 1 max 60
// output: Hello
// output: -----
func sayTextUnderlined() {
	sayUnderlined("Hello", 5)
}
```

"underline" and "dashes" are words no other piece has. They are what will choose this piece.

**3. Write the tests.** Add requests to `new-code.txt`, in wording that is not in your labels. On the left are the pieces that should be written, with their values. Between the two parts is a tab.

```
sayTextUnderlined "Menu" 4	underline "Menu" with 4 dashes
sayTextUnderlined "Prices" 6	print "Prices" and under it a line of 6 dashes
```

**4. Train.** `bash train.sh` compiles the piece and runs it: as written, with its number at 1 and at 60, with awkward text, and together with all the other pieces. Then it prints the score.

```
26 example functions and 19 pieces, 212 labels, 53 blanks, 63 test lines
...
ok     underline "Menu" with 4 dashes  ->  sayTextUnderlined "Menu" 4
ok     print "Prices" and under it a line of 6 dashes  ->  sayTextUnderlined "Prices" 6
```

**5. Use it.**

```
$ bash run.sh 'underline "Menu" with 4 dashes'
...
func main() {
	sayUnderlined("Menu", 4)
}
...
--- saved as generated/main.go and generated/main_test.go ---
--- its tests pass: TestProgram ---
--- running it now ---
Menu
----
```

The test program came with it. Its `TestProgram` looks for `Menu`: the first output line of the piece shows the text blank, so it is kept. The second, `-----`, shows none of the blanks' values, so it is only checked for the example as written.

**An exercise: one label for a missed word.** The shipped `new-code.txt` has two requests that go wrong:

```
WRONG  show "Bytes:" and the power 2 to 10  ->  sayTextPower "Bytes:" 10 2   (expected sayTextPower "Bytes:" 2 10)
WRONG  repeat the text "Clap" 12 times  ->  (not new code: the stored function printTimesTable)   (expected sayTextTimes "Clap" 12)
new code: 126 of 128 requests get the expected pieces (98%)
```

Take the second one. "Not new code" means the request went to the chooser. Look the words up to see why:

```
$ bash run.sh words text
text           string strings texted texting texts
               used by: the functions
```

"text" is a word that only the stored functions use, so the request never reaches the writer. Teach the pieces that word. Add one label to `sayText`:

```go
// label: print the text "Hello"
```

Train again, and that line is gone: the score reads `new code: 127 of 128`, or `129 of 130` if you added the two requests from the steps above. The new label is not a copy of the test request. It teaches the missing word in other words, which is what makes the fix carry over to requests you have not tested.

The first miss is of another kind. The right piece is chosen, and the two numbers go into the wrong blanks: [Numbers in new code](#numbers-in-new-code) says why. It is left in the file as a reminder that a score below 100% is normal, and that the list should hold the requests that fail as well as the ones that pass.

### Word families

The model matches whole words. Word families decide which spellings count as the same word. They come from two places.

**Word forms, made for you.** For every word in a label, the trainer adds the regular -s, -ed and -ing spellings, using the spelling rules from school:

| Rule | Example |
|---|---|
| Add the ending | count: counts, counted, counting |
| Drop the e | reverse: reversed, reversing |
| Double the last letter of a short word | flip: flipped, flipping |
| Change y to ie | copy: copies, copied |
| Add es after s, x, z, ch, sh and o | echo: echoes |

The rules have no dictionary. They also make words nobody uses, such as "helloed". Those cost a few hundred bytes each in the model file and do no harm. Forms are made from the word you wrote, so write the plain form in a label: from "count" you get "counting", but from "counting" you only get "countings". Words of one or two letters get no forms.

**Joining words do not vote.** These words are left out of the labels and of every request:

```
a an the of to and for in on it is me my i that this with at by from as be are then
```

They stand in the labels of most functions, so their votes say little, and sometimes they outvoted the word that mattered. When the sample had twelve functions, "a calculator that adds" picked the hello function, because "a" was in the labels of nine of them and in none of the labels for adding. With today's 26 functions the same thing would happen to "a program that repeats": with every word voting it gets the hello function, and without the joining words it gets `echoUntilQuit`.

**Numbers do not vote among the functions.** A number in a label, as in "count from 1 to 10", shows where a request will carry its own number. It says nothing about which function is wanted. With numbers voting, "is 100 even" picked the function that sums a run of numbers, because of its label "from 1 to 100", and "a triangle 10 rows tall" picked the counting function. Among the pieces, numbers are counted instead: see [Numbers in new code](#numbers-in-new-code).

A label needs at least one word that is neither a joining word nor a number.

**`examples/families.txt`, written by you.** One family per line. The first word names the family.

```
# Words that mean the same in requests for these examples
reverse flip backwards backward
quit stop exit

# "times" would be taken for a form of "time" (the clock). Here it means
# multiply, so it goes in that family.
multiply times multiplication

# "evening" would be taken for "even" + "ing". It stays on its own.
evening
```

- A word in the file is never moved by the spelling rules. The file always wins.
- A line with one word keeps that word on its own.
- A word can be in one family only.
- Lines that start with `#` are comments.

Two warnings. The spelling rules sometimes join words that only look alike, as the comments above show. Run `bash run.sh words` after training and read the list. And every word you add to a family is a new way to be wrong: with "flip" in the reverse family, "flip a coin" picks `reverseText` with a 100% match.

### The base main and helpers

Every program starts from the same base: `package main`, the imports the chosen functions need, and a `main` that calls them.

Declarations in `functions.go` that have no labels are the base helpers. A helper is added to a program only when a chosen function or piece uses it. A helper may have inputs: the values in its brackets, which the caller hands over. It may also give back a result. The sample has 23. These six read, remember and print:

| Helper | What it does |
|---|---|
| `keyboard` | One shared reader for typed input, so several functions can take turns reading |
| `ask(question)` | Prints a question and returns the typed line |
| `askNumber(question)` | Asks until the user types a whole number |
| `answer` | Holds the last line the user typed when a piece asked a question |
| `sayTimes(text, times)` | Prints a text a number of times |
| `sayCounted(text, times)` | Prints a text a number of times, with the count in front of each line |

These seventeen give back a result. Each has test lines, and the last column shows the first one:

| Helper | What it gives back | Test lines | The first one |
|---|---|---|---|
| `add(a, b)` | The sum of two whole numbers | 3 | `add(2, 3) = 5` |
| `subtract(a, b)` | The first number with the second taken away | 3 | `subtract(10, 3) = 7` |
| `multiply(a, b)` | The product of two whole numbers | 3 | `multiply(4, 5) = 20` |
| `divide(a, b)` | How many times the second number fits into the first | 3 | `divide(20, 4) = 5` |
| `remainder(a, b)` | What is left over after dividing | 3 | `remainder(7, 2) = 1` |
| `square(n)` | A number multiplied by itself | 3 | `square(7) = 49` |
| `power(base, exponent)` | A number multiplied by itself several times | 4 | `power(2, 10) = 1024` |
| `factorial(n)` | The whole numbers from 1 up to a number, multiplied | 4 | `factorial(5) = 120` |
| `largest(a, b)` | The bigger of two whole numbers | 4 | `largest(3, 9) = 9` |
| `average(a, b, c)` | The mean of three whole numbers | 4 | `average(4, 8, 9) = 7` |
| `area(width, height)` | The area of a rectangle | 3 | `area(3, 4) = 12` |
| `perimeter(width, height)` | The distance around a rectangle | 3 | `perimeter(3, 4) = 14` |
| `percentOf(percent, amount)` | A percentage of an amount | 4 | `percentOf(20, 50) = 10` |
| `sumBetween(first, last)` | The whole numbers from a first to a last number, added up | 4 | `sumBetween(1, 10) = 55` |
| `isPrime(n)` | Whether a number is prime | 5 | `isPrime(7) = true` |
| `isLeapYear(year)` | Whether a year has 366 days | 4 | `isLeapYear(2024) = true` |
| `letterGrade(score)` | The letter for a score out of 100 | 6 | `letterGrade(95) = "A"` |

### Adding a function

1. Edit `examples/functions.go` in your editor, or open `snippets.html` in a browser, add the function there, and export the file into the `examples` folder. [TEMPLATES.md](TEMPLATES.md) has a template for each kind of example, and the page has the same templates under "Add from a template".
2. Run `bash train.sh`. It tells you if the function does not compile, fails its check, or uses a helper that fails a test line.
3. Try it: `bash run.sh "your request"`. That also writes its test program and runs it.

### What to add next

Everything in this table is training data. None of it needs a change to the program. The last column names the template in [TEMPLATES.md](TEMPLATES.md) to start from.

| Idea | What to write | Template |
|---|---|---|
| More math: the smaller of two numbers, a discount price, a unit price at the grocery store, minutes turned into hours and minutes | A helper with `test:` lines | 2 |
| More programs that ask, work something out and print: a tip calculator, a shopping total with tax, a grade average, kilometres to miles | A function that calls your helper | 3 |
| More values a request can set: the even numbers up to a number, a row of stars of a given width | A function with a blank | 4 |
| More lines for new code: the remainder, the smaller of two numbers | A piece that prints a result | 7 |
| New code that asks for a number while it runs and works with it: `ask "Side?" for a number, then print "Area:" the number squared` | A variable and two pieces | 8 |
| Text jobs: count the vowels of a word, check for a palindrome, find the longest word | A helper that takes a text and gives back a result, with test lines such as `isPalindrome("level") = true`, and a function that asks for the text | 2 and 3 |

Add one example at a time, train, and add a few requests for it to `requests.txt` or `new-code.txt`. Template 8 was tried that way before it was written down: with all eight templates added to the sample, every label still picked its own example, and the two test lists scored the same as without them.

Three things need more than training data. They would be changes to the program:

- A result that feeds the next calculation in new code, such as an area and then 10 percent of that area. A piece has its own values and does not see the line before it. The typed number of template 8 is the one thing that is carried from line to line, the same way the typed answer is.
- A decision or a loop that is written from the request, such as "if the number is over 10, say so". Today a loop lives inside a helper that a person wrote.
- Numbers below zero and numbers with a point in a request. Blanks take whole numbers from 0 up.

## The snippets page

Open `snippets.html` by double-clicking it. Nothing is installed or uploaded. The page needs an internet connection for its styling.

- **Edit:** import `functions.go`, change labels, blanks, checks and code, add functions and pieces, export the file. The base helpers, with their test lines, are the last entry in the list.
- **Add from a template:** the eight examples of [TEMPLATES.md](TEMPLATES.md), each with the helper it needs.
- **Word families:** edit, import and export `families.txt`, and look up which family a word is in and whether the functions, the pieces or both use it.
- **Try a request:** trains inside the page and shows the program you would get, with blanks filled in or new code written, including programs with several functions. Under the program is its test program. Both can be copied or downloaded.
- **Check the labels:** lists labels that pick the wrong function.
- **Trigger words:** trains inside the page and shows the list that `bash run.sh triggers` prints, for the examples as they are in the page. Type words or a request to look them up. The list can be copied or downloaded.
- **How to label a function:** the labeling guide, with examples.

The page picks the same function as the Go program, fills blanks the same way, and writes the same new code, the same test program and the same list of trigger words. It cannot compile Go, so only training proves that a new function works, and only `go test` runs a test program. The page checks the shape of a test line. Whether the result is right is found by training.

## Labeling in short

The model counts words. Each word in a label votes for that label's function.

- Write labels the way people ask: "ask for a name and say hello".
- Say it several ways, with the plain form of each word. The trainer adds "counts", "counted" and "counting" to "count". It does not know that "reverse" and "backwards" mean the same until a label or the families file says so.
- Small joining words such as "a", "the" and "to" do not vote, so they cannot set a function apart. Numbers do not vote among the functions either.
- Put a function's own numbers into a label ("count from 1 to 10"). That teaches which word comes before each blank.
- For a piece with numbers, put the piece's own numbers into every label (`say "Hello" 3 times`, `print "Sum:" 2 plus 3`), and give it a word the other pieces do not have, such as "times" or "plus".
- Give a helper that works something out a few `test:` lines, with inputs that could go wrong.
- Put the word that sets the function apart, such as "sum" or "even", in most of its labels.
- Keep labels short, and give the functions a similar number of labels.
- Keep `requests.txt` and `new-code.txt` separate. When a test request fails, add a label that says it differently. Do not copy the test request.
- After a change, read [the trigger words](#listing-the-trigger-words). A function's telling word should stand at the top of its own list.

The full guide is at the bottom of `snippets.html`.

## Measuring it

`requests.txt` holds requests that are not labels, each with the function it should get:

```
countWords	how many words are in a sentence
```

`bash train.sh` prints the score after training. `requests.txt` has 166 requests, in five groups:

| Group | Requests | How they were made |
|---|---|---|
| 1 | 40 | The first test list, for the first twelve functions |
| 2 | 24 | Written before word families and blanks were built |
| 3 | 32 | Requests wrapped in small words, the way people really ask ("please make me a program that adds two numbers") |
| 4 | 42 | For the fourteen math functions, written before those functions had labels. Labels were then changed and added after looking at the misses |
| 5 | 28 | Written at the same time as group 4, and scored once, after the labels were final. Nothing was changed for them |

The table shows the same list with the upgrades switched on one at a time. The rows were measured with the model code of the tutorial page, which gives the same answers as the Go program.

| Model | Group 1 | Group 2 | Group 3 | Group 4 | Group 5 | All 166 |
|---|---|---|---|---|---|---|
| Exact words only, as it was at first | 36 | 20 | 30 | 39 | 27 | 152 |
| With word forms | 37 | 23 | 32 | 39 | 27 | 158 |
| With word forms and `families.txt` | 40 | 24 | 32 | 40 | 27 | 163 |
| With joining words left out of the vote | 40 | 23 | 32 | 40 | 27 | 162 |
| With numbers left out of the vote too. This is the model you train | 40 | 24 | 32 | 40 | 26 | 162 |

What the rows show:

- Word forms fixed six requests and broke none. One of the six: "calculator that adds" now counts "adds" as "add".
- `families.txt` fixed five and broke none. Its `reverse flip` line fixed "flip a string around", its `repeat echo` line fixed "parrot program that repeats me", and its `time clock` line fixed "show the clock".
- Leaving out the joining words fixed nothing on this list and broke one request. Leaving out the numbers fixed that one and broke another. On this list the last two rows are one request behind the third.

So why are the last two upgrades in the model? Because of requests that the list does not hold. They were found by asking, not by scoring:

| Request | With that upgrade off | With it on |
|---|---|---|
| a program that repeats | `sayHello`, 19% | `echoUntilQuit`, 55% |
| make a list for me | `gradeLetter`, 20% | `countUp`, 88% |
| is 100 even | `sumUpTo`, 48% | `checkEvenOrOdd`, 98% |
| a triangle 10 rows tall | `countUp`, 35% | `printTriangle`, 68% |
| add 10 and 100 | `sumUpTo`, 72% | `addTwoNumbers`, 85% |

The first two rows are about joining words and the last three about numbers. A test list measures what is on it. These five requests could be added to it, but then they would be tuned to as well, so they are shown here instead.

**The four misses.** With 162 of 166, these go wrong:

| Request | Picks | Should pick | Why |
|---|---|---|---|
| what is the sum of the numbers up to 50 | `addTwoNumbers` | `sumUpTo` | "sum" and "numbers" are the adding function's strongest words |
| total of the numbers from 1 to 10 | `addTwoNumbers` | `sumUpTo` | The same. "from" and "to" would tell them apart, and those are joining words |
| sum the numbers from 1 to 20 | `addTwoNumbers` | `sumUpTo` | The same |
| how many times does one number go into another | `printTimesTable` | `divideTwoNumbers` | "times" is in the multiply family |

The first two are from group 4 and the last two from group 5. Group 5 is the number to trust most: 26 of 28, on requests that no label was tuned for. Group 4 started at 37 of 42 and reached 40 after the labels were tuned on it.

Read the whole table with care. The `families.txt` lines and the changes to the vote were made after seeing requests fail, which is tuning to the test list. The labels and the test requests also have the same author. Requests that are not on the list still go wrong:

| Request | What happens | Why |
|---|---|---|
| flip a coin | Picks `reverseText`, 95% match | "flip" carries all the points of "reverse". There is no coin function to pick. |
| what is 100 minus 1 | Picks `showDateAndTime`, 71% match | No label of a function has the word "minus", so only "what" votes, and it is in two labels of the clock function. |
| print the time 3 times | Picks `printTimesTable` | "times" is in the multiply family. The vote does not see that "3 times" means: do it three times. |
| say hello and count to ten | Picks `countUp` | One request gives one function. Give two requests instead. |
| count from 10 to 1 | Picks `countUp` and fills in 10 and 1 | The program counts up, so it prints nothing. Its test program fails and says so. Ask for "count down from 10 to 1". |

`bash run.sh triggers` with the request after it shows which word did it. [Listing the trigger words](#listing-the-trigger-words) has the second row as its example.

**Word pairs were tested and left out.** A common way to give a vote a sense of word order is to count pairs of neighbouring words, so that "times table" counts as one thing. Two ways were tried when the sample had twelve functions: a bonus for every pair that a function's labels have, and pairs trained together with the single words. Both got 94 or 95 of the 96 test requests of that time, where single words got 96. The request they lost: "multiplying a number by one through ten" moved from the times table to the counting function. On 50 other requests the pairs changed 1 to 6 answers, with one clear gain: "ask for a sentence" moved to the function that counts words.

The reason is the amount of data. The 53 labels those functions had hold 143 different pairs, and 129 of them appear once. Word order is used where it is safe instead: the word in front of a number, and the words around a text in quotes.

Your own requests are the real test. When one fails, add a label that says it differently, then run the whole list again: a fix can break something else, as the fourth row of the table shows.

### Measuring new code

`new-code.txt` does for the writer what `requests.txt` does for the chooser. Each line has the pieces a request should be written with, a tab, and the request:

```
sayTextTimes "Hi" 3	say "Hi" 3 times
askText "Your name?", sayAnswerTimes "Hello," 3	ask "Your name?" then say "Hello," with the answer 3 times
```

The left side is what `run.sh` prints after "one piece for each text:": each piece by name, followed by what goes into its blanks. `(3 kept)` stands for a number blank that keeps the example's own 3.

`bash train.sh` prints this score under the first one. The file has 128 requests, and 126 are written as it says. How those were made matters for what the number means:

| Requests | When they were written | Score |
|---|---|---|
| 44 | Before the four pieces with numbers existed. The labels were then tuned on them: one label was reworded and one was added. | 44 of 44 |
| 24 | At the same time. They were scored once, and no label was changed for them. | 23 of 24 |
| 38 | Before the eleven pieces that print a result had labels. The labels were then tuned on them and on the 68 above. | 37 of 38 |
| 22 | At the same time. They were scored once at the end, and no label was changed for them. | 22 of 22 |

The second and the fourth row are the more honest numbers: 45 of 46 together. The two misses are still in the file. `repeat the text "Clap" 12 times` is the exercise in [Teach it a new line](#teach-it-a-new-line), and `show "Bytes:" and the power 2 to 10` has its two numbers turned around. All four sets have the same author as the labels, who knows how the vote works. Requests from other people will do worse. [Numbers in new code](#numbers-in-new-code) lists requests that go wrong.

Adding the eleven math pieces changed the vote among the pieces, so the older requests were scored again. Right after the new pieces were added, 61 of the first 68 were written as before. Counting the numbers next to a text, instead of treating every number as the same word, and four changed labels brought that back to 67.

## Use it in Ollama

```
bash ollama-setup.sh
ollama run code-writer "ask for a name and say hello"
```

The script trains, loads `code-model.gguf` into Ollama as `code-writer`, and checks that Ollama gives the same program as this one for every test request. The check compares the programs as the model stores them, before any blank is filled. To save a program to a file:

```
ollama run code-writer "count to ten" > count.go
go run count.go
```

By hand, after training: `ollama create code-writer -f Modelfile`. Run `ollama create` again after every retrain, because Ollama keeps its own copy of the file.

In Ollama, one message gives a program with one function. For several functions in one program, use `run.sh`.

**What Ollama does and does not do.** Word families are inside the model file: every spelling is one of its tokens, so Ollama knows "flipping" too, and joining words and numbers are simply not among its tokens. Three things are not done in Ollama:

- Blanks are not filled. The model's whole answer is one stored program, and it cannot write a new number into it. `ollama run code-writer "count to 20"` gives the counting function with its own numbers, 1 and 10.
- New code is not written. The model file holds the chooser only. `ollama run code-writer 'say "Hi"'` answers with a stored function, and the words inside the quotes take part in the vote.
- No test program comes with the answer. The test lines and the input and output lines are stored in the model file, and the Go program is what turns them into `main_test.go`.

For all three, ask through `run.sh`.

## Use it in llama.cpp

```
llama cli -m code-model.gguf
```

Then type a request. For one answer and exit:

```
llama cli -m code-model.gguf -p "ask for a name and say hello" -st
```

To install llama.cpp and run it as a server, see [TUTORIAL.md](../TUTORIAL.md#step-4-load-it-in-llamacpp) in the folder above. The steps are the same for this model. With `llama serve -m code-model.gguf`, the model's name in requests is `code-model`.

As in Ollama, llama.cpp knows the word families. It does not fill blanks, does not write new code and does not write a test program.

## In a team

- Review a change to `examples/functions.go` the way you review any code. It is ordinary Go.
- Review `examples/families.txt` the same way. A new family changes which function a word votes for.
- Let `bash train.sh` be the gate. It fails when a function does not compile or does not pass its check, or when a helper fails one of its test lines, and it prints the scores on `requests.txt` and `new-code.txt`.
- Ask for test lines on every helper that works something out. They cost one line each, and every program that uses the helper is tested with them.
- Keep the test program with the program. `bash run.sh build "request"` writes both into the `generated` folder, and `go test` in that folder runs them again.
- Keep `requests.txt` and `new-code.txt` out of the labels, and agree on the scores a change must keep.
- Rebuild `code-model.gguf` from the examples instead of passing the file around. It needs only Go and a CPU, so it can run in your normal build pipeline.

## Troubleshooting

| Message | Fix |
|---|---|
| `Go not found` | Run setup first. |
| `No model yet` | Run `bash train.sh`. |
| `a program does not compile` | The message names the function and the error. `go vet ./examples` shows the line in `functions.go`. |
| `failed its check` | The program ran but did not print an `output:` line. The message shows what it printed. |
| `a helper function does not give the result its test line says` | The message lists each test line that failed, with the result the helper gave. Fix the helper, or the line. |
| `a test line does not fit its function` | The call in a test line does not compile, for example a text where the helper takes a number. The message shows the line and what the compiler said. |
| `write it as "area(3, 4) = 12", with the spaces gofmt would use` | A test line has other spacing. Copy the spelling from the message. |
| `has test lines, so it must give back exactly one result` | Test lines only work on a helper with one result. |
| `has test lines, but they belong on helper functions` | A function with labels is checked by its `input:` and `output:` lines. Move the working-out into a helper and test that. |
| `should print ..., but it printed` with `An output line that shows a blank's own value` | An output line is not true for other values of a blank. See [Output lines and blanks](#output-lines-and-blanks). |
| `a test FAILED, so the program was not run` | The program that was written does not print what its test program looks for. Read the match line and the blanks line: the request may ask for something the function was not built for, such as counting up from 10 to 1. |
| `this model file was made before test programs were written` | `code-model.gguf` is from an older version. Run `bash train.sh`. |
| `was still running after 10s` | A loop never ends, or the function waits for more than the `input:` lines give it. |
| `share the label` | Two functions have the same label. Change one. |
| `must be written as func name()` | Remove the parameters and the result, and ask the user for the values instead. |
| `I don't know how to write ... yet` | No word in the request is in any label. Add a function, or a label that uses those words. `bash run.sh triggers` lists the words it knows. |
| `has 2 blanks for numbers, but the request has 3 numbers` | Leave only the numbers that should go into the program, written in digits. |
| `takes a number from 1 to 40` | The number in the request is outside the blank's range. Change the request, or the blank's `min` and `max`. |
| `blank 10 is not in the function's code` | A `blank:` line must name a number or a text that the code uses. |
| `blank 1 is in the code 3 times` | Put the value in a variable so that it is written once. |
| `with its blanks set to ... stopped with an error` | The function breaks at the smallest or largest value of a blank. Fix the code, or narrow `min` and `max`. |
| `with its blanks filled in (line ...)` | A filled-in program does not compile. A common cause is a text blank used as a `Printf` format. |
| `is already on line` | A word is in `families.txt` twice. A word can be in one family only. |
| `has no word that votes` | The label is made of joining words, numbers and quoted text only. Add a word that says what the function does. |
| `is a piece, so it needs exactly one blank for text` | Give the piece one `blank:` line with text in double quotes. It can have `blank:` lines for numbers as well. |
| `has a number in it, but ... has no blank for a number` | A label of a piece has a number, and the piece has no place for one. Add a `blank:` line for the number, or take it out of the label. |
| `has no blank for a number, so it cannot use` | The request has a number next to a text, and the piece chosen for that text takes none. Leave the number out, or say what it is for, as in "3 times". |
| `takes 2 numbers, but the words around ... have 3` | Leave only the numbers that belong to that text. Ask for a stored function, such as counting, in a request of its own. |
| `the request has the number -5, which cannot go into a program here` | Write whole numbers from 0 up, in digits only: no minus sign, no point and no comma. |
| `(not new code: the stored function ...)` in the score | A word outside the quotes is used by the functions only. `bash run.sh triggers` followed by the request shows which one: it has a dash under new code. Give a piece a label with that word. |
| `The pieces must work together in one main` | A piece cannot run twice in a row, usually because it makes a variable with `:=`. Set a variable that a helper declares. |
| `the text in quotes was not used` | The chosen function has no blank for text. To print or ask a text, start the request with a word such as "say" or "ask". |
| `one program can use ... with one set of values` | Two requests for the same function gave different numbers. Ask for it once. |
| `the Ollama model is out of date or was changed` | Run `ollama create code-writer -f Modelfile` again. |

## Files

| File | Purpose |
|---|---|
| `examples/functions.go` | The training data: example functions and pieces with labels and blanks, and the base helpers with their test lines |
| `examples/families.txt` | Words that mean the same, one family per line |
| `requests.txt` | Requests the model is not trained on, for scoring |
| `new-code.txt` | Requests for new code, each with the pieces it should be written with, for scoring the writer |
| `main.go` | The commands: train, write, tests, build, run, chat, score, words, triggers |
| `matcher.go` | Picks the function for a request |
| `families.go` | Word forms and word families: which spellings count as one word |
| `blanks.go` | Puts numbers and quoted text from a request into a function |
| `writer.go` | Writes new code: one piece for every text in quotes, with its numbers |
| `code.go` | Reads the examples and writes programs |
| `tests.go` | Writes the test program that comes with every program |
| `triggers.go` | Lists every trigger word under the function or piece it leads to |
| `check.go` | Compiles and runs every program and every test line during training |
| `gguf.go` | Stores the model as a GGUF file that Ollama and llama.cpp can load |
| `ollama.go` | Compares Ollama's answers with this program's |
| `main_test.go`, `features_test.go`, `tests_test.go`, `triggers_test.go` | Automated tests |
| `code-model.gguf` | The model trained from the sample functions |
| `Modelfile` | Loads `code-model.gguf` into Ollama |
| `snippets.html` | Browser page for editing functions, labels, blanks, test lines and word families, with templates and the labeling guide |
| `TEMPLATES.md` | Sample templates: a function, a helper with test lines, a function with a blank, four kinds of pieces, and test requests |
| `TUTORIAL.md` | How full-size models learn to write code, and how this folder compares |
| `generated/` | Made by `run.sh`: the last program, its test program and a `go.mod` |
| `setup`, `train`, `run`, `ollama-setup` | `.sh` for Mac / Linux, `.bat` for Windows |
