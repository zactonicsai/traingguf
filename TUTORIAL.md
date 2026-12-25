# Build your own model first

A walk from a text file to a model running in llama.cpp and Ollama, all on your own computer. Allow about 15 minutes.

## Why start with your own small model

Before paying for a large model or a graphics card, build the smallest model that could do the job.

| Reason | What it means here |
|---|---|
| You know how it will respond | It answers with one of your labels, or `unknown`. Nothing else. The same sentence always gets the same answer. |
| It runs on the CPU you already have | The sample model is an 11 KB file. On a 2-core machine with no graphics card it trained in under a second and answered in about 5 milliseconds. |
| It costs nothing to run | No graphics card, no cloud account, no charge per request. Your sentences never leave your machine. |
| It gives you a number to beat | Its score on your test file is the baseline. A bigger model has to beat that score on the same file to be worth paying for. |

The small model has clear limits too. Step 2 shows them, and step 6 shows when to move on.

## What you need

- **Go 1.21 or later**, for steps 1 to 3. Setup can install it.
- **llama.cpp**, only for step 4.
- **Ollama**, only for step 5.

On Windows, use the `.bat` file with the same name wherever a step says `bash something.sh`.

## Step 1: Build the model

```
bash setup.sh
bash run.sh train
```

```
15 sentences, 3 labels [negative positive question], 76 words
training accuracy: 100.0%
wrote model.gguf
```

The model learned from `training.txt`, where every line is a label, a Tab, and a sentence:

```
positive	I love this product, it works great
negative	This broke after two days
question	How do I reset my password?
```

Replace the sample lines with your own, by hand or with `editor.html`, and train again. [README.md](README.md) has the details of the file format.

## Step 2: Know how it will respond

The whole behavior fits in four lines:

| The sentence | The answer |
|---|---|
| Contains words from your training file | The label those words vote for |
| Contains none of those words | `unknown` |
| Comes after earlier messages or a system prompt | Only the newest message counts |
| Is sent again | The same answer, every time |

Try one sentence:

```
bash run.sh predict "It broke, I want a refund"
```

```
prediction: negative
  negative        98.0%
  positive        1.8%
  question        0.3%
```

The percentages are each label's share of the vote. A close split means the model is unsure.

Then score it on sentences it has not seen. `test.txt` has the same format as `training.txt`:

```
bash run.sh score
```

```
WRONG  expected positive     got negative     Everyone at work loves it
ok     expected positive     got positive     Delivery was quick and the packaging was lovely
...
score: 6 of 9 correct (67%)
```

Read the wrong ones. "Everyone at work loves it" fails because the model has seen "love" but never "loves", and the one time it saw "work" was in a complaint. It matches exact words and does not understand meaning. More training sentences fix that. A cleverer setting does not.

You can also read everything the model learned. This lists every word it knows, under the label that word leads to on its own:

```
bash run.sh triggers
```

```
negative
  after           91.0%
  broke           91.0%
  days            91.0%
  two             91.0%
...
positive
  was             97.6%
  happy           92.4%
...
question
  ?               99.9%
  can             88.8%
...
76 trigger words, for 3 labels.
```

"broke" under negative makes sense. "two" is there only because the sample has one sentence with it, "This broke after two days". The list also explains the wrong answer above: of the five words in "Everyone at work loves it" the model knows two, "work" and "it", and both stand under negative.

This is what the small model buys you: you can check every case that matters before anyone depends on it.

## Step 3: Test it on your own CPU

Measured on a 2-core cloud machine with no graphics card:

| What | Result |
|---|---|
| Size of `model.gguf` | 11 KB |
| Training on the 15 sample sentences | under 10 milliseconds |
| One answer from this program | about 5 milliseconds |
| One answer through Ollama | about 5 milliseconds |
| Memory used by llama.cpp's server with the model loaded | about 23 MB |

To time it on your machine, on Mac or Linux:

```
time ./txt2gguf score model.gguf test.txt
```

On Windows, in PowerShell:

```
Measure-Command { .\txt2gguf.exe score model.gguf test.txt }
```

Training the same file again on the same machine gives exactly the same `model.gguf`, byte for byte. A result you can repeat is a result you can check.

## Step 4: Load it in llama.cpp

Install llama.cpp. Its README lists these options:

```
# Mac or Linux
curl -LsSf https://llama.app/install.sh | sh

# Windows PowerShell
irm https://llama.app/install.ps1 | iex
```

You can also download a pre-built release or build it from source. See https://github.com/ggml-org/llama.cpp.

**Chat in the terminal.** Run this in the project folder, then type a sentence:

```
llama cli -m model.gguf
```

```
> It broke and I want a refund
negative
```

For one answer and exit:

```
llama cli -m model.gguf -p "It broke and I want a refund" -st
```

**Serve it to other programs.**

```
llama serve -m model.gguf
```

It prints `model model is ready on http://localhost:9931`. The model's name is the file name without `.gguf`, and every request has to include it:

```
curl http://localhost:9931/v1/chat/completions \
  -H "Content-Type: application/json" \
  -d '{"model":"model","messages":[{"role":"user","content":"How do I reset my password?"}]}'
```

The answer is in `choices[0].message.content`. Press Ctrl+C to release the model, then run `llama service stop` to stop the background service.

The `curl` lines in this tutorial are written for Mac, Linux, or Git Bash on Windows.

Older llama.cpp builds have separate programs instead: `llama-cli -m model.gguf` and `llama-server -m model.gguf --port 8080`.

Tested with llama.cpp built from source on 23 December 2026 (version 1.2.0-dev).

## Step 5: Load it in Ollama

Install Ollama from https://ollama.com/download and open it. Then:

```
bash ollama-setup.sh
ollama run sentence-labeler "It broke and I want a refund"
```

The script trains, loads `model.gguf` into Ollama, and scores it on `test.txt`. By hand, with your own model name, it is three commands:

```
bash run.sh train
ollama create my-custom-model -f ./Modelfile
ollama run my-custom-model "It broke and I want a refund"
```

Other programs can ask Ollama over HTTP:

```
curl http://localhost:11434/api/chat \
  -d '{"model":"sentence-labeler","stream":false,"messages":[{"role":"user","content":"It broke and I want a refund"}]}'
```

The answer is in `message.content`. Run `ollama create` again after every retrain, because Ollama keeps its own copy of the file.

Tested with Ollama 0.40.25. This program, llama.cpp and Ollama give the same label for a sentence.

## Step 6: Decide whether you need more

Each step up this ladder does more and costs more.

| Step | What it adds | What it costs |
|---|---|---|
| 1. This model, with more training sentences | Covers more words | Your time |
| 2. A local language model given your examples: `bash ollama-setup.sh llama3.2` | Copes with wording it has never seen | A 2 GB download and slower answers. Still free, still on your machine. |
| 3. Fine-tuning a model on your data | A model shaped to your task | A graphics card, much more data, more skill |
| 4. A hosted model, paid per request | The strongest models with no hardware to run | Ongoing fees, and your text leaves your machine |

Move up one step only when the score on the same test file shows that the cheaper step is not good enough. Step 2 prints its score on `test.txt` too, so the comparison is one command.

## Keeping it simple in an organization

A team that already works in an orderly way can treat this model like any other small piece of software. Nothing new is needed.

- **One owner and one folder.** One team owns the folder and decides what goes in.
- **Training data is plain text in version control.** A change to `training.txt` is reviewed like a change to code. The reviewer can read every line.
- **One test file that nobody trains on.** The score on `test.txt` decides whether a change ships. Agree on the pass mark and write it down.
- **The model file is built, never edited.** `model.gguf` comes from `training.txt` and one command. Anyone can rebuild it and get the same file on the same machine.
- **One command per step, the same on every machine.** `setup`, `test`, `run` and `ollama-setup` need only a CPU, so they run on a laptop and in your normal build pipeline alike.
- **Write down what each label means.** One sentence per label, as `#` comment lines at the top of `training.txt`, so two people label the same sentence the same way.
- **Decide what happens on `unknown`.** Usually it goes to a person. An honest `unknown` is better than a guess.
- **Keep private data out.** The words in the training file are stored in the model file as readable text.
- **Add complexity only with evidence.** Move up the ladder in step 6 when the test score says so, and for no other reason.

| Who | Does what |
|---|---|
| Subject expert | Writes and corrects sentences and labels, with `editor.html` or a text editor |
| Reviewer | Reads the change and checks that the score did not drop |
| Engineer | Owns the scripts and loads the model into Ollama or llama.cpp |

## Where next

- [README.md](README.md) is the reference for every command and file.
- [code-training](code-training/README.md) applies the same idea to code: a model that writes small Go programs from labeled example functions. It also knows word forms ("counting" counts as "count"), can put a number from the request into the program, and can write a new program from texts in quotes, with a number where you ask for one (`say "Hi" 3 times`) or a result (`show "Area:" the area of 6 by 4`). Every program it writes comes with a test program. Its [tutorial](code-training/TUTORIAL.md) explains how full-size models learn to write code, and how they differ from this one.
