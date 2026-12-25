# How LLMs learn to write code

The model in this folder picks one of 26 functions. The models behind coding assistants write code nobody showed them. This tutorial explains how they get there, in plain steps, and what you can borrow for your own examples.

Makers of the newest models do not publish every detail of their training. Everything below comes from published research. The links are in [Sources](#sources).

## The short version

1. A code model reads a huge amount of code and learns to predict what comes next.
2. It is then shown pairs of a request and the code that answers it, so it learns to follow requests.
3. It can also learn from running code, because a test can say whether an answer worked.
4. It is measured by running its answers against tests it has never seen.

Your labeled functions are a small version of steps 2 and 4. The `input:` and `output:` checks are a small version of step 3. The test program that is written with every program borrows the other half of step 4: an answer is judged by running tests.

## This folder next to a full-size model

| | This folder | A full-size code model |
|---|---|---|
| Learns from | 26 functions and 18 pieces, with 210 labels | Terabytes of public code |
| What it learns | Which words point to which function | Which piece of code tends to come next, anywhere |
| What it produces | One of your functions with its blanks filled in, or a few of your pieces joined in a new order, with the texts and numbers of the request | New code, one small piece at a time |
| Can write something new | No | Yes, and it can be wrong |
| How you know it works | Every program is compiled and run during training, and every program comes with a test program that you can run | Tests on problems kept out of training |
| What it needs | Any CPU, and under a minute | Far more computing power than one machine |

## A chooser and a writer

The model in this folder and a model such as Claude or Gemini are saved in the same kind of file, and both learn with the same loop: guess, check, adjust. Inside they are different machines.

This one is a **chooser**. The words of a request vote for one of 26 finished functions.

A big model is a **writer**. It predicts one token, adds it to the text, and predicts the next, until the answer is done.

| | This folder | A big model |
|---|---|---|
| Numbers it learned | 5,038: one for each pair of 146 word families and 26 functions, and of 69 word families and 18 pieces | Billions. StarCoderBase, a published code model, has 15.5 billion ([Li et al., 2023][starcoder]). Makers of the newest models do not publish theirs. |
| Layers | One, with most of its parts set to fixed numbers by the Go program | Many, and every one is learned |
| Attention | Fixed. Every word of the request counts the same. | Learned. Each token works out which earlier tokens matter to it ([Vaswani et al., 2017][transformer]). |
| Word order | Ignored when choosing a function. Used in two small places: the word in front of a number, and the words around a text in quotes. | Used everywhere |
| Tokens | A whole word in, a whole program out | Small pieces of words, in and out ([Sennrich et al., 2015][bpe]) |
| A word it never saw | Counts as zero | Is cut into pieces it has seen |
| How it goes wrong | It picks the wrong function | It can write code that looks right and is not |
| Reading what it learned | Easy. `bash run.sh triggers` prints every word it reacts to and what that word leads to, on a few pages. | Hard. Finding out what the numbers inside a network do is a research field of its own, called interpretability ([Olah et al., 2020][circuits]). |

### How the training differs

**This folder has one short stage.** The model learns from 210 labels that you wrote. Only the two tables of points are adjusted, one for the functions and one for the pieces: 200 rounds, well under a second. The rest of the model file is filled in by the Go program with fixed numbers, and none of that is learned. Running each program, and each test line of a helper, is a gate: a failure stops training, but it teaches the model nothing.

**A big model has several stages.** They are steps 3, 5, 6 and 7 below.

1. *Read and predict* (step 3). Nobody labels the data. The next token in the text is the answer key, and every number in the model is adjusted.
2. *Follow requests* (step 5). Training on pairs of a request and a good answer. This is the stage most like your label lines.
3. *Learn from feedback* (step 6). Answers are scored, and the model is adjusted toward what scored well. In this folder a failed run only blocks a bad example. There the score steers the learning.
4. *Measure* (step 7). Tests on problems kept out of training. Your version is `requests.txt`.

### What word families and blanks borrow

This folder closes three gaps with rules you can read. A big model closes the same gaps with numbers it learned.

| Gap | A big model | This folder |
|---|---|---|
| Word forms: "counting" and "count" | Words are cut into smaller pieces, so a rare or new word is still made of pieces the model knows ([Sennrich et al., 2015][bpe]) | Spelling rules add counts, counted and counting to every label word |
| Words that mean the same: "flip" and "reverse" | Each word becomes a list of numbers, and training moves words that are used alike close together ([Mikolov et al., 2013][word2vec]) | A line in `examples/families.txt`, written by hand |
| Details: the 20 in "count to 20" | Attention lets each position look at every other one ([Vaswani et al., 2017][transformer]), so the model can carry the 20 from the request into the code it writes | A `blank:` line. Ordinary code copies the 20 in after the model has chosen |

The rules cover the cases you list and nothing else. They are also exact: you can read why "flipping" matched. What a big model learns covers far more, and it can still be wrong.

### Word order, and a first small writer

Two more gaps, closed in the same spirit.

| Gap | A big model | This folder |
|---|---|---|
| Word order: "count to 20 from 5" | Every token knows its position, and attention uses it ([Vaswani et al., 2017][transformer]) | The labels show which word stands in front of each number: "from 1", "to 10". A number in a request goes where the same word points. |
| Writing something that was not stored | It writes every answer token by token | Pieces: tiny examples with one blank for text. For each text in quotes, one piece is written into `main`, in the order of the request. A second small vote, on the words around each text, chooses the piece. |
| A call with inputs: "say "Hi" 3 times" | It writes the call token by token, `sayTimes(`, `"Hi"`, `,`, `3`, `)`, because it has seen a great many calls | A piece whose line is the call, with a blank for the text and a blank for the number. The request's values are copied into the blanks. The helper that is called has inputs and comes along. |
| A result: "show "Area:" the area of 6 by 4" | It writes the code for it token by token, the call or the arithmetic | A piece whose line prints what a helper gives back: `fmt.Println("Area:", area(6, 4))`. The request's numbers are copied into the call. The helper works out the result when the program runs, and its test lines were run in training. |
| A test for the answer | It can be asked to write tests, and those are written token by token too | `main_test.go` is put together from the training data: the `input:` and `output:` lines of the examples, and the `test:` lines of the helpers. Nothing in it is invented. |

The pieces make this folder a writer in the smallest possible way. It can produce a program nobody stored, such as five questions followed by three lines of text. It still cannot produce a line of code that is not one of your pieces.

**Numbers and inputs are taught, not programmed.** The Go program has no rule for "3 times". It only knows that a piece may have blanks for numbers, and that the vote among the pieces counts the numbers next to a text without looking at which numbers they are. The rest is training data: a helper `sayTimes(text string, times int)`, and a piece with the line `sayTimes("Hello", 3)` and labels such as `say "Hello" 3 times`. One label with a 3 in it then covers every number. The pieces that print a sum, an area or a percentage are taught the same way. To add a new kind of line you add a helper, a piece and a few test requests, and train: [README.md](README.md#teach-it-a-new-line) walks through one.

Seen from a big model, this is the smallest form of an idea it uses all the time. A function with inputs is one piece of code that does many jobs, depending on what the call hands it. A big model learns to write both the function and the calls. Here a person writes the function, training proves that it runs, and the program writes the call.

**Word pairs were tried in the vote and left out.** Counting pairs of neighbouring words is the usual first step toward word order. It was tried when the sample had twelve functions. On the 96 test requests of that time, which single words all got right, it broke one or two. The 53 labels those functions had hold 143 different pairs, and 129 of them appear once, so there is too little to learn from. A big model sees every pair, and every longer run of words, a great many times. The same test showed what does help at this size: leaving the small joining words, such as "a" and "the", out of the vote.

**Why the blank is filled outside the model.** The whole answer of this model is one token, a stored program. It can choose which one, but it cannot change what is inside. Copying a number into the answer means writing the answer piece by piece, which is what a writer does. So in Ollama and llama.cpp, which run the model file and nothing else, "count to 20" gives the counting function with its own numbers. The `run` script fills the blank.

## Step 1: Collect a lot of code

Code models learn from public source code. Codex was a general language model trained further on public code from GitHub, and a version of it powered GitHub Copilot ([Chen et al., 2021][codex]).

Later projects published their data. The Stack is an open dataset of 3.1 TB of permissively licensed source code in 30 programming languages. Developers can check whether their code is in it and ask for it to be removed ([Kocetkov et al., 2022][stack]).

Cleaning the data matters as much as collecting it:

- **Remove copies.** The Stack's authors found that removing near-duplicate files clearly improved the models trained on it ([Kocetkov et al., 2022][stack]).
- **Remove personal data.** The StarCoder team built a step that redacts personal information before training ([Li et al., 2023][starcoder]).

**Your version:** one label points to one function, and nothing private goes into `functions.go`.

## Step 2: Cut the code into tokens

A model does not see letters or lines. The text is cut into tokens: short pieces such as `func`, `Print`, `(` or part of a longer name. Each token becomes a number.

**Your version:** much simpler. A token is a whole word: every spelling of every word family is one token. The answer is one token too, and it holds a whole program.

## Step 3: Predict the next token, over and over

This is where most of the learning happens. The model is shown code with the end hidden and asked for the next token. It is corrected, and the process repeats an enormous number of times. Nobody has to label anything, because the code itself is the answer key.

Two published examples show the scale:

- **StarCoderBase** has 15.5 billion parameters and was trained on 1 trillion tokens from more than 80 programming languages, plus GitHub issues, commits and notebooks ([Li et al., 2023][starcoder]).
- **Code Llama** did not start from nothing. It began as Llama 2, which had already learned from general text and code, and was then trained on 500 billion tokens of mostly code, or 1 trillion for the largest version ([Rozière et al., 2023][codellama]).

Nobody gives the model rules for Go or Python. It picks up syntax, common library calls and naming habits because they help it guess the next token.

## Step 4: Fill in the middle

In an editor, you usually want code inserted between what is already above and below the cursor. Models learn this with a simple change to the data: take a file, cut a piece out of the middle, and move it to the end. The model then learns to write the missing piece after seeing both sides. This does not hurt its normal left-to-right writing ([Bavarian et al., 2022][fim]).

StarCoder and the smaller Code Llama models were trained this way ([Li et al., 2023][starcoder]; [Rozière et al., 2023][codellama]).

## Step 5: Teach it to follow requests

After step 3 a model continues code. It does not yet answer "write a function that...". For that it is trained further on pairs: a request, and the code that answers it. Code Llama has separate "Instruct" versions made this way ([Rozière et al., 2023][codellama]).

The pairs come from several places:

- **People** write or collect them.
- **Another model** writes them. Code Alpaca is about 20,000 pairs that a model generated from 21 starting tasks ([Wei et al., 2023][magicoder]).
- **Another model, inspired by real code.** For Magicoder, a model was shown random snippets of open-source code and asked to invent a realistic problem and solution from each. That gave 75,000 pairs. The aim was pairs that are more varied and realistic than a model invents on its own ([Wei et al., 2023][magicoder]).

**Your version:** this is the step `functions.go` copies. A label is the request. The function is the answer.

## Step 6: Learn from running the code

Code has something ordinary writing lacks: you can run it and see whether it works.

**At answer time.** AlphaCode wrote a very large number of candidate programs for each problem, filtered them by how they behaved when run, and grouped the rest. It reached about the level of the median competitor in programming contests ([Li et al., 2022][alphacode]).

**At training time.** In reinforcement learning the model tries, gets a score, and is adjusted toward what scored well. For code, the score has usually come from running the result. SWE-RL used a cheaper score: how close the model's fix is to the real fix that developers merged, learned from the history of open-source projects. Its 70-billion-parameter model solved 41.0% of SWE-bench Verified, a set of real GitHub issues checked by people ([Wei et al., 2025][swerl]).

**Your version:** the `input:` and `output:` lines. No function gets into the model unless its program ran and printed the right thing. The `test:` lines do the same for the helpers: none gets in unless every one of its test lines gives the result it states.

## Step 7: Measure with tests it has not seen

A model can look good by repeating what it saw in training. So it is judged by running its code on problems kept out of training.

| Benchmark | What it contains | How an answer is judged |
|---|---|---|
| HumanEval | 164 programming problems written by hand, because the model had already seen much of GitHub ([Chen et al., 2021][codex]) | Unit tests |
| MBPP | 974 short Python tasks for entry-level programmers, each with three tests ([Austin et al., 2021][mbpp]) | The three tests |
| SWE-bench | 2,294 real issues from 12 Python projects on GitHub ([Jimenez et al., 2023][swebench]) | The project's own tests must pass after the model's change |

Early scores were low. The first Codex solved 28.8% of HumanEval with one attempt per problem ([Chen et al., 2021][codex]). When SWE-bench came out, the best model solved 1.96% of it ([Jimenez et al., 2023][swebench]). Scores have risen a great deal since. The way of checking has stayed the same: run the code.

**Your version:** `requests.txt`. It holds requests that are not labels, and `train` prints how many get the right function. The benchmarks judge every answer by running tests, and this folder borrows that too: each program it writes comes with a test program, and `run.sh` runs it before the program. One difference matters. A benchmark's tests are written by people who know what the answer should do. The tests here are built from the examples, so they can only check that a program does what its examples promise, not that it is the program you wanted.

## Step 8: Adapt a model instead of starting over

Few teams train a model from nothing. They take an existing one and adjust it for their task.

LoRA made this cheap. The original model is frozen, and a small set of extra numbers is trained beside it. For GPT-3 this cut the numbers being trained by a factor of 10,000 and the graphics memory needed by a factor of 3 ([Hu et al., 2021][lora]).

The training data for this is the same kind of pairs as in step 5: a request and its answer.

## So how does a model "learn to code"?

It is never given the rules of a language. It is given examples and a score.

- From predicting the next token, it absorbs how code is usually written.
- From request and answer pairs, it learns to respond to what a person asks.
- From tests, it learns that code which runs correctly is what counts.

That is also why it can be confidently wrong. It produces code that looks like working code. Only running it shows whether it is.

## What to borrow for your own examples

| What the big projects do | What it looks like in this folder |
|---|---|
| Remove duplicates | One label, one function. Use **Check the labels** in `snippets.html`. |
| Pair each request with an answer | `label:` lines above each function |
| Make the requests varied | Say each label several ways |
| Let forms of a word share what they learned | Word forms: the trainer adds counts, counted and counting to "count" |
| Treat words with one meaning alike | `examples/families.txt` |
| Use details from the request | `blank:` lines for numbers and quoted text |
| Run the code before trusting it | `input:` and `output:` lines, checked on every `train` |
| Check the small parts on their own | `test:` lines on the helpers, such as `area(3, 4) = 12` |
| Hand over a test with the code | `main_test.go`, written with every program and run by `run.sh` |
| Test on unseen problems | `requests.txt`, never copied into the labels |
| Look at what the model learned | `bash run.sh triggers`: every word it reacts to, and what that word leads to |
| Keep private data out | No names, keys or customer text in `functions.go` |

## Where to go from here

Eight steps toward the big models, cheapest first. Steps 1 and 3 are built into this folder, with a small start on steps 6 and 7. The first four keep every answer instant and exact.

1. **Word forms and families.** Done. "counting" counts as "count", and "flip" as "reverse". Joining words do not vote. See [README.md](README.md#word-families).
2. **Word pairs.** Count "times table" or "not happy" as one thing in the vote. Tried and left out: see above. Worth trying again when you have a few hundred labels.
3. **Blanks.** Done. A number or quoted text from the request goes into the function, and the word in front of a number says where. See [README.md](README.md#blanks-numbers-and-text-from-the-request).
4. **Splitting requests.** Turn "ask my name, then count to ten" into two steps. The program can already put several functions into one `main`, and it already splits a request at its texts in quotes when it writes [new code](README.md#new-code-for-text-in-quotes).
5. **Match by meaning.** A small embedding model turns a sentence into a list of numbers that stands for its meaning. One widely used example, all-MiniLM-L6-v2, makes 384 numbers per sentence and has about 23 million numbers of its own ([model card][minilm]), which is small enough for a laptop CPU. You pick the function whose labels land closest to the request. "flip" then lands near "reverse" with no families file, and you still hand back tested code.
6. **A small writer as a helper.** When the chooser does not know, give the request to a local language model from ollama.com. Put your closest functions in its prompt so it writes in the same style. It will sometimes be wrong, so compile and run what it writes before anyone sees it. The checking half is already here: this folder tests each of its own programs before running it.
7. **A tiny writer of your own.** The pieces are a first step: new programs from ready-made lines. The next step is a model with a few layers and real attention that writes the lines itself. It can be trained on a laptop, and it needs far more than 210 examples. `tutorial.html` in the folder above lists a course and a small program for this.
8. **Learn from a big model.** Have a big model write request and program pairs, the way the Magicoder pairs were made ([Wei et al., 2023][magicoder]). Keep only the pairs that pass your checks, and fine-tune a small open model on them. A few dozen examples are far too few for this, and it usually needs a graphics card.

Keep `requests.txt` and `new-code.txt` as the measure at every step. If a bigger model does not beat the small one on your own requests, you do not need the bigger model.

## Sources

- [Chen et al., 2021][codex]. Evaluating Large Language Models Trained on Code. Codex and HumanEval.
- [Kocetkov et al., 2022][stack]. The Stack: 3 TB of permissively licensed source code.
- [Li et al., 2023][starcoder]. StarCoder: may the source be with you!
- [Rozière et al., 2023][codellama]. Code Llama: Open Foundation Models for Code.
- [Bavarian et al., 2022][fim]. Efficient Training of Language Models to Fill in the Middle.
- [Wei et al., 2023][magicoder]. Magicoder: Empowering Code Generation with OSS-Instruct. Also describes Code Alpaca.
- [Li et al., 2022][alphacode]. Competition-Level Code Generation with AlphaCode.
- [Wei et al., 2025][swerl]. SWE-RL: Advancing LLM Reasoning via Reinforcement Learning on Open Software Evolution.
- [Austin et al., 2021][mbpp]. Program Synthesis with Large Language Models. MBPP.
- [Jimenez et al., 2023][swebench]. SWE-bench: Can Language Models Resolve Real-World GitHub Issues?
- [Hu et al., 2021][lora]. LoRA: Low-Rank Adaptation of Large Language Models.
- [Vaswani et al., 2017][transformer]. Attention Is All You Need. The transformer, the design behind today's language models.
- [Sennrich et al., 2015][bpe]. Neural Machine Translation of Rare Words with Subword Units. Cutting words into pieces.
- [Mikolov et al., 2013][word2vec]. Efficient Estimation of Word Representations in Vector Space. Words as lists of numbers.
- [all-MiniLM-L6-v2 model card][minilm]. A small sentence embedding model.
- [Olah et al., 2020][circuits]. Zoom In: An Introduction to Circuits. Reading what the numbers inside a neural network do.

[codex]: https://arxiv.org/abs/2107.03374
[stack]: https://arxiv.org/abs/2211.15533
[starcoder]: https://arxiv.org/abs/2305.06161
[codellama]: https://arxiv.org/pdf/2308.12950
[fim]: https://arxiv.org/abs/2207.14255v1
[magicoder]: https://arxiv.org/abs/2312.02120
[alphacode]: https://arxiv.org/abs/2203.07814v1
[swerl]: https://arxiv.org/abs/2502.18449
[mbpp]: https://arxiv.org/abs/2108.07732
[swebench]: https://arxiv.org/abs/2310.06770
[lora]: https://arxiv.org/pdf/2106.09685
[transformer]: https://arxiv.org/abs/1706.03762
[bpe]: https://arxiv.org/abs/1508.07909
[word2vec]: https://arxiv.org/abs/1301.3781
[minilm]: https://huggingface.co/sentence-transformers/all-MiniLM-L6-v2
[circuits]: https://distill.pub/2020/circuits/zoom-in/
