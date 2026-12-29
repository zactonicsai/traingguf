# Code Training Model Studio

Welcome! This project is a **web app** that lets you chat with your own local AI code-writing model (`code-model.gguf`), watch it write real Go programs, test those programs automatically, and run them right in your browser.

> **New here?** Read **[GUIDE.md](GUIDE.md)** for the full step-by-step walkthrough with lots of **school** and **grocery store** examples explaining how everything works under the hood!

---

## The Big Picture (Think of a Grocery Store!)

Imagine you walk up to a grocery store sandwich counter:

1. **You (the Web Browser)** look at the menu and write your order on a slip of paper:
   *"Make me a program that figures out change at the shop!"*
2. **The Cashier (`code-training-web.exe`)** takes your order slip (an HTTP **Request**) and hands it to the kitchen.
3. **The Chef + Recipe Book (`codegen.exe` + `code-model.gguf`)** reads your words, picks the best matching recipe (or mixes pieces together for brand-new recipes!), and writes both the Go program (`main.go`) and a checklist to test it (`main_test.go`).
4. **The Taste-Tester (Go Compiler & Scratch Folder)** cooks the program on a clean piece of scratch paper (a temporary folder), runs the tests to make sure it works, runs the program with sample inputs, and throws away the scratch paper afterward.
5. **The Cashier** hands the finished program, test results, and output back to you (an HTTP **Response**) in the webpage!

```text
  +----------------------+      Request ("average my 3 grades")      +---------------------------+
  |   Webpage in Browser |  =======================================> |  Web Server (Go)          |
  |  - Chat Window       |                                           |  code-training-web.exe    |
  |  - Process Window    |  <======================================= |  http://127.0.0.1:8080    |
  +----------------------+      Response (Go code + test + output)   +-------------+-------------+
                                                                                   |
                                           +---------------------------------------+-----------------------------------+
                                           |                                                                           |
                                           v                                                                           v
                            +-------------------------------+                                           +-------------------------------+
                            | Code Training Model Backend   |                                           | Scratch Paper (Temp Folder)   |
                            | traingguf\code-training\      |                                           | - Writes main.go & tests      |
                            |   codegen.exe                 |                                           | - Runs `go test`              |
                            |   code-model.gguf             |                                           | - Runs program with stdin     |
                            +-------------------------------+                                           +-------------------------------+
```

---

## Quick Start (3 Easy Steps)

Open a Command Prompt or PowerShell window in `C:\Users\zcstr\code-training-web`:

### Step 1: Set everything up
```bat
setup.bat
```
*(In PowerShell: `.\setup.ps1` · In Git Bash/Mac/Linux: `./setup.sh`)*

This checks that Go is installed, checks that the `code-training` model is built and trained, and compiles `code-training-web.exe`.

### Step 2: Verify everything works
```bat
verify.bat
```
*(In PowerShell: `.\verify.ps1` · In Git Bash/Mac/Linux: `./verify.sh`)*

This runs all automated tests **and** starts a temporary copy of the server to test real **school** and **grocery store** prompts from start to finish.

### Step 3: Start the web server
```bat
run.bat
```
*(In PowerShell: `.\run.ps1` · In Git Bash/Mac/Linux: `./run.sh`)*

Then open your web browser and go to: **http://127.0.0.1:8080**

Press `Ctrl + C` in the terminal window whenever you want to stop the server.

---

## Fun Examples to Try Right Away

### School Examples
| Type this in the Chat Window | What the model builds | Try typing this in the Stdin box |
|---|---|---|
| `average my three grades` | Asks for 3 test scores and prints the average | `85` *(line 1)*, `90` *(line 2)*, `95` *(line 3)* |
| `ask for my score and tell me my grade` | Turns a number score into a letter grade (A, B, C, D, F) | `92` |
| `count "Lap" 5 times` | Numbers gym laps `1 Lap` through `5 Lap` | *(none needed)* |
| `say "Study for science!" 3 times` | Prints a study reminder 3 times | *(none needed)* |
| `ask for a name and say hello` | Greets a student by name | `Maya` |

### Grocery Store Examples
| Type this in the Chat Window | What the model builds | Try typing this in the Stdin box |
|---|---|---|
| `how much change do I get at the shop` | Asks for price & money paid, prints change due | `13` *(line 1)*, `20` *(line 2)* |
| `print "Apples:" 12` | Prints an inventory count for apples | *(none needed)* |
| `print "Total cost:" 12 plus 30` | Adds two grocery prices and prints `Total cost: 42` | *(none needed)* |
| `print "Each person gets:" 24 divided by 6` | Splits 24 snacks equally among 6 friends | *(none needed)* |
| `say "Fresh Market"` *(Shift+Enter)* `print "Total:" 4 plus 9` | Multi-line request! Builds a mini grocery receipt | *(none needed)* |

---

## What Every File in This Folder Does

| File | Plain-English Explanation |
|---|---|
| `main.go` | The **web server** (the store cashier). It serves the webpage, talks to `codegen.exe`, and runs Go tests and programs safely. |
| `main_test.go` | Automated **checkups** that test the web server automatically (like a practice quiz before the real test). |
| `go.mod` | A tiny 3-line ID card telling Go the project's name (`code-training-web`) and Go version. |
| `static/index.html` | The **skeleton** of the webpage (buttons, chat window, process window, pop-up menus). |
| `static/style.css` | The **paint and layout** (colors, dark mode, fonts, spacing, side-by-side panes). |
| `static/app.js` | The **wiring** inside the webpage that sends your chat messages to the server and displays the replies. |
| `setup.bat` / `setup.ps1` / `setup.sh` | **Setup scripts** that check Go, check/train the backend model, and build `code-training-web.exe`. |
| `verify.bat` / `verify.ps1` / `verify.sh` | **Verification scripts** that run unit tests and send live school & grocery requests to prove the server works. |
| `run.bat` / `run.ps1` / `run.sh` | **Start scripts** that launch the web server on `http://127.0.0.1:8080`. |
| `README.md` | This quick-start overview. |
| `GUIDE.md` | Full middle-school-friendly guide explaining every feature, concept, script, and API endpoint! |

---

## Customizing Port or Model Location

Want to run on a different port (say `9090`) or point to a different `code-training` folder?

```bat
run.bat -addr 127.0.0.1:9090 -model-dir C:\Users\zcstr\traingguf\code-training
```

You can also set environment variables `ADDR` and `CODE_MODEL_DIR`.

---

## Troubleshooting

- **"Go not found"**: Install Go 1.21 or newer from https://go.dev/dl/, close and reopen your terminal, and run `setup.bat` again.
- **"Model not ready" in the webpage**: Make sure `C:\Users\zcstr\traingguf\code-training` has both `codegen.exe` and `code-model.gguf`. Running `setup.bat` fixes this automatically!
- **"Only one usage of each socket address" (port 8080 is busy)**: Another program is already using port `8080`. Either stop that program or start this server on another port: `run.bat -addr 127.0.0.1:8081`.
- **The model says "I don't know how to write ... yet"**: Click the **Triggers** button in the top bar (or type `triggers` in chat) to see every word the model recognizes!
