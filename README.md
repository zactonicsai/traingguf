# txt2gguf

Trains a small sentence labeler from labeled sentences and saves it as `model.gguf`. The same file works in three places:

- this program: `bash run.sh predict "your sentence"`
- Ollama: `ollama create my-model -f Modelfile`, then `ollama run my-model "your sentence"`
- llama.cpp: `llama cli -m model.gguf`

All three give the same label for a sentence.

New here? Open [tutorial.html](tutorial.html) in a browser. It is a beginner's tutorial for both models in this project, with live demos, the math in small steps, a quiz and a certificate. See [The tutorial page](#the-tutorial-page).

[TUTORIAL.md](TUTORIAL.md) is the written walk-through: building the model, testing it on your own CPU, and loading it into llama.cpp and Ollama. This README is the reference.

## Why build your own model first

- **You know how it will respond.** It answers with one of your labels or `unknown`, and the same sentence always gets the same answer. `bash run.sh triggers` lists every word it knows with the label that word leads to.
- **It runs on the CPU you have.** The sample model is 11 KB and answers in milliseconds. There is no graphics card to buy and no charge per request.
- **It gives you a number to beat.** If a bigger model does not score higher on your own test file, you do not need it.

For teams: keep the training file in version control, keep one test file that nobody trains on, and rebuild the model with one command. The tutorial has a short section on [keeping it simple in an organization](TUTORIAL.md#keeping-it-simple-in-an-organization).

## Quick start

Unzip the folder, open a terminal in it, then run:

| Step | Mac / Linux | Windows |
|---|---|---|
| 1. Check Go and build | `bash setup.sh` | `setup.bat` |
| 2. Test | `bash test.sh` | `test.bat` |
| 3. Train and try it | `bash run.sh` | `run.bat` |
| 4. Score it on unseen sentences | `bash run.sh score` | `run.bat score` |
| 5. Load it into Ollama | `bash ollama-setup.sh` | `ollama-setup.bat` |

In PowerShell, put `.\` in front, as in `.\setup.bat`.

Step 3 trains on `training.txt`, writes `model.gguf`, then lets you type sentences to label. Press Enter on an empty line to quit.

## Requirements

Go 1.21 or later. There are no other packages to install. Ollama is only needed for step 5.

If Go is missing or too old, setup asks before it downloads anything:

- **Mac / Linux:** downloads Go from Google's official server, verifies its checksum, and puts it in `.tools` inside this folder. It needs `curl` and `tar`, and no admin rights. Delete `.tools` to remove it.
- **Windows:** installs Go for the whole computer with `winget`. Windows may ask for admin approval. Without `winget`, install Go from https://go.dev/dl/ and run setup again.

To skip the question, use `bash setup.sh --yes` or `setup.bat /y`.

## Training file format

One example per line: the label, a Tab, then the sentence.

```
# lines starting with # are ignored
positive	I love this product, it works great
negative	This broke after two days
question	How do I reset my password?
```

- Use a real Tab, not spaces.
- Use at least two labels, spelled the same way every time. `Positive` and `positive` count as different.
- Aim for a similar number of sentences per label, ideally 50 or more each.
- Save the file as UTF-8 plain text.

The included `training.txt` is only a 15-line sample. Replace it with your own data.

## Edit the training file in your browser

Open `editor.html` in a browser by double-clicking it. Nothing is installed or uploaded. The page needs an internet connection for its styling.

1. **Import file** and pick `training.txt`, or **Load sample**.
2. Add labels and sentences, change a sentence's label, or delete sentences.
3. Under **Test a sentence**, type one to see which label it gets.
4. **Export file**, then move the downloaded file into this folder in place of the old `training.txt`.
5. Run `bash run.sh` or `bash ollama-setup.sh` again to use the new data.

The test trains the same labeler inside the page, so it shows the label that `run.sh` and Ollama will give once you retrain.

A label with no sentences is not saved in the exported file. Comment lines from the imported file are not kept.

## Commands

On Windows, use `run.bat` in place of `bash run.sh`.

```
bash run.sh train                              # training.txt -> model.gguf
bash run.sh train mydata.txt mymodel.gguf      # your own file names
bash run.sh predict "It broke, I want a refund"
bash run.sh predict "It broke" mymodel.gguf
bash run.sh score                              # test.txt: how many get the right label
bash run.sh score mytest.txt mymodel.gguf
bash run.sh triggers                           # every word the model knows, and the label it leads to
bash run.sh triggers mymodel.gguf
```

Relative file names are looked up in this folder. Training again overwrites the GGUF file.

"Training accuracy" is measured on the same sentences the model learned from, so it looks better than real results. To judge it fairly, use `score`. It reads `test.txt`, which has the same format as `training.txt` but holds sentences the model was not trained on.

## List the trigger words

A trigger word is a word the model reacts to. This command lists every word the model knows, under the label a sentence gets when that word is the only known word in it:

```
$ bash run.sh triggers
Trigger words: every word the model knows, and the label it leads to.

A sentence with one of these words alone gets the label the word is listed
under. The percentage says how sure the model is with that word alone. In a
longer sentence every known word votes, so a word can be outvoted by the
others.

negative
  after           91.0%
  broke           91.0%
  days            91.0%
  two             91.0%
...
question
  ?               99.9%
  can             88.8%
  how             87.7%
...
76 trigger words, for 3 labels.
```

The list for the sample fits on two screens, so you can read what the model learned before anyone depends on it. Some of it makes sense: "broke" leads to negative, and a question mark to question. Some of it is an accident of a small training file: "two" and "after" lead to negative only because the sample has one sentence with them, "This broke after two days". A word under a label it has nothing to do with means the model needs more sentences with that word.

`bash run.sh predict "two"` gives the same label and the same percentage. To see how several words vote together, use `predict` with the whole sentence.

## Use it in Ollama

1. Install Ollama from https://ollama.com/download and open it.
2. Run `bash ollama-setup.sh` (Windows: `ollama-setup.bat`).
3. Try it: `ollama run sentence-labeler "It broke and I want a refund"`

Step 2 trains `model.gguf` from `training.txt`, writes a `Modelfile` that loads it, creates the Ollama model `sentence-labeler`, and scores it on `test.txt`. Nothing is downloaded.

To do it by hand, with your own model name:

```
bash run.sh train
ollama create my-custom-model -f ./Modelfile
ollama run my-custom-model "It broke and I want a refund"
```

The `Modelfile` is short, because the labels, the words and the chat format are all inside `model.gguf`:

```
FROM ./model.gguf
PARAMETER temperature 0
PARAMETER num_predict 8
```

Tested with Ollama 0.40.25. If `ollama create` fails with an older version, update Ollama.

## Use it in llama.cpp

Install llama.cpp from https://github.com/ggml-org/llama.cpp, then run this in the project folder and type a sentence:

```
llama cli -m model.gguf
```

For one answer and exit:

```
llama cli -m model.gguf -p "It broke and I want a refund" -st
```

To serve it to other programs, run `llama serve -m model.gguf`. [TUTORIAL.md](TUTORIAL.md#step-4-load-it-in-llamacpp) shows the request to send and how to stop it. Older llama.cpp builds use `llama-cli` and `llama-server` instead.

Tested with llama.cpp built from source on 23 December 2026 (version 1.2.0-dev).

## What the model does

`model.gguf` is a very small language model. It knows only the words in your training file, and each word votes for or against each label. Its whole reply is the winning label.

- It answers `unknown` when it knows none of the words in the sentence.
- It labels one message at a time. It ignores system prompts and earlier messages in a chat.
- It can't chat, explain itself, or follow instructions.
- Words it has not seen count for nothing, and it does not understand meaning or word order. "Not good" is just "not" plus "good".

## Add to it and tune it

1. Add sentences or labels to `training.txt`, by hand or with `editor.html`.
2. Run `bash run.sh train`, then `bash run.sh score`. If you use Ollama, run `bash ollama-setup.sh` instead: it retrains, reloads the model and prints the same score.
3. Compare the score with the previous one.
4. Read `bash run.sh triggers` again. It shows which label each of your new words leads to.

What helps most:

| Try | Why |
|---|---|
| More sentences per label | Every new word the model sees is one more it can use. This matters more than anything else. |
| Sentences like the ones it gets wrong | Use new wording. Don't copy the `test.txt` sentences into `training.txt`, or the score stops meaning anything. |
| The words your real sentences use | The model only matches exact words: "refund" does not cover "refunded". |
| A bigger `test.txt` | 20 or more unseen sentences per label gives a score you can trust. |

With the 15-sentence sample, the model gets 6 of the 9 `test.txt` sentences right. Expect that to improve mainly with more training sentences.

## For better accuracy: use a full language model

A model such as `llama3.2` understands meaning, so it copes with wording it has never seen. This option does not use `model.gguf`: it gives the base model your labels and example sentences to follow.

```
bash ollama-setup.sh llama3.2
```

The first run downloads the base model, about 2 GB. It then writes a `Modelfile` with your labels and the first 8 sentences per label, creates `sentence-labeler`, and scores it on `test.txt`, so you can compare the two approaches.

To tune this version, change one thing at a time and compare the score:

| Try | How |
|---|---|
| Better examples | Put your clearest sentences first in `training.txt` |
| Explain the labels | In `Modelfile`, describe each one, as in `- negative: complaints, faults, refund requests` |
| Different base model | `bash ollama-setup.sh <model name>`, or a language model's GGUF file: `bash ollama-setup.sh ./other-model.gguf` |
| More examples | Raise `examplesPerLabel` in `ollama.go`. If you have many labels or long sentences, raise `num_ctx` too |

**Running the script normally overwrites `Modelfile`.** After editing it by hand, use `bash ollama-setup.sh --keep`.

## Code training

The [code-training](code-training/README.md) folder applies the same idea to code. It trains a model that writes small Go console programs from labeled example functions, builds a test program for each one, and loads into Ollama and llama.cpp the same way. It has its own README, scripts, sample templates, a page for editing function snippets, and a tutorial on how full-size models learn to write code.

The code model has upgrades that the sentence labeler does not have:

- **Word families.** "counting" counts as "count", and "flip" as "reverse". Regular word forms are made by spelling rules, and words that mean the same are listed in a small file. Small joining words such as "a" and "the" do not vote.
- **Blanks.** A number from the request goes into the program, and the word in front of it says where: `"count to 20 from 5"` gives a program that counts from 5 to 20.
- **New code.** `say "Hi" then ask "Your name?"` gives a program that is not stored anywhere. It is written from the texts in quotes, one line each.
- **Numbers and function inputs in new code.** `say "Hi" 3 times` is written as `sayTimes("Hi", 3)`: a call to a helper function with two inputs, both taken from the request. A new kind of line is taught by adding examples to the training file, with no change to the program.
- **Math functions and results.** Fourteen functions work something out, such as an area, an average or a grade. New code can print a result too: `show "Area:" the area of 6 by 4` is written as `fmt.Println("Area:", area(6, 4))`. The working-out sits in helper functions that carry their own test lines, such as `area(3, 4) = 12`.
- **A test program for every program.** `bash run.sh build "find the area of a rectangle"` writes `main.go` and `main_test.go` and runs the tests. A program that does not print what its examples promise is stopped before it runs.

The code model can list its trigger words too. There `bash run.sh triggers` shows every word under the function, or the line of new code, that it leads to.

Its tutorial also compares the model with the big ones, such as Claude and Gemini, and lists eight steps for growing it.

## The tutorial page

Open `tutorial.html` by double-clicking it. Nothing is installed or uploaded. The page needs an internet connection for its styling, typeface and GitHub icon. Without one it still works, with plainer looks.

It has 16 short chapters, shown one at a time:

- what a model and training are, starting with the positive, negative and question sentences
- how the words vote and how the points are learned, with the numbers on screen
- code training: labels, the `input:` and `output:` checks, how to label well, and a lab for tuning
- nine upgrades for the code model, with a demo of each: word families, blanks, joining words, word order for numbers, writing new code, numbers in new code, helpers with test lines, results in new code, and a test program for every program
- running everything on your own computer, with Ollama and llama.cpp
- how full-size models learn to write code, and how they differ from this one, with links to the research
- a map of every file in this folder, and where to learn more
- a quiz of 24 questions, and a certificate to print or save at 18 or more right (75%)

Pop-ups explain each term and hold the extra detail and the references. There is a light and a dark mode. The colors were checked for contrast and for color-blind readers, and nothing depends on color alone.

The demos train the two sample models in the browser, the same way the Go programs do. In testing, the page and the programs gave the same answer for every request and sentence compared, and the same test program for every request.

**The GitHub button.** Open `tutorial.html` in a text editor, find `const REPO_URL = '';` near the top of the script, and put your repo's address between the quotes. Until then the button opens the list of files instead.

**Progress** (chapter, quiz score, name on the certificate) is kept in the browser's own storage on that computer. Nothing is sent anywhere.

## Troubleshooting

| Message | Fix |
|---|---|
| `Go not found` | Run setup first. |
| `expected label<TAB>sentence` | That line has no Tab. Some editors insert spaces when you press Tab. |
| `need at least 2 different labels` | Add sentences with a second label. |
| `none of those words appeared in the training file` | Add training sentences that use similar words. |
| `Ollama isn't running` | Open the Ollama app, or run `ollama serve`. |
| `failed to validate GGUF with llama-quantize` | The `model.gguf` was made by the first version of this program. Run `bash run.sh train`, then `ollama create` again. |
| `was made by an older version of txt2gguf` | Same fix: train again. |
| `was not made by txt2gguf` | `predict` only reads GGUF files this program made. |
| Ollama still gives old answers | Run `ollama create` again after every retrain. Ollama keeps its own copy of the file. |

## Files

| File | Purpose |
|---|---|
| `main.go` | Reads the training file, trains the labeler, predicts |
| `gguf.go` | Writes the labeler into `model.gguf` as a language model, and reads it back |
| `ollama.go` | Writes the Modelfile and scores an Ollama model |
| `triggers.go` | Lists every word the model knows under the label it leads to |
| `main_test.go`, `ollama_test.go`, `triggers_test.go` | Automated tests |
| `go.mod` | Go project file |
| `training.txt` | Sample data |
| `test.txt` | Unseen sentences for scoring |
| `model.gguf` | The model trained from the sample `training.txt` |
| `Modelfile` | Loads `model.gguf` into Ollama |
| `editor.html` | Browser page for editing and testing the training file |
| `tutorial.html` | Browser tutorial for beginners: both models, the math, labeling, tuning, a quiz and a certificate |
| `TUTORIAL.md` | Step-by-step guide: build, test on your CPU, load into llama.cpp and Ollama |
| `code-training/` | The same idea for code: a model that writes small Go programs |
| `setup`, `run`, `test`, `ollama-setup` | `.sh` for Mac / Linux, `.bat` for Windows |
