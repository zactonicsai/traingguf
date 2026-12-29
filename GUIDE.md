# Complete Guide: How Everything Works (Middle School Edition!)

This guide explains **every single piece** of `code-training-web` in plain, everyday language using examples from **school** and the **grocery store**. No fancy college jargon required!

---

## Table of Contents

1. [What Is a Web Server? (The Grocery Store Counter)](#1-what-is-a-web-server-the-grocery-store-counter)
2. [How Does the Code Training Model Think? (Study Flashcards & Mad Libs)](#2-how-does-the-code-training-model-think-study-flashcards--mad-libs)
3. [Tour of the Webpage (Every Button & Window Explained)](#3-tour-of-the-webpage-every-button--window-explained)
4. [School Examples to Try in Chat](#4-school-examples-to-try-in-chat)
5. [Grocery Store Examples to Try in Chat](#5-grocery-store-examples-to-try-in-chat)
6. [How Requests & Responses Travel (All 7 API Endpoints Explained)](#6-how-requests--responses-travel-all-7-api-endpoints-explained)
7. [Safety Rules: Scratch Paper & Timers](#7-safety-rules-scratch-paper--timers)
8. [Every Setup, Verify, and Run Script Explained](#8-every-setup-verify-and-run-script-explained)

---

## 1. What Is a Web Server? (The Grocery Store Counter)

When you visit a website, two programs talk to each other:

- **The Browser (Chrome, Edge, Firefox)** is like **you standing in line at the grocery store deli**. You ask for something and look at what you get back.
- **The Web Server (`code-training-web.exe`)** is like **the worker behind the deli counter**. It listens for orders, prepares them in the back, and hands them over the counter.

Here are 4 key words you will see in this project, translated into everyday English:

| Tech Word | Everyday Meaning | Grocery Store / School Analogy |
|---|---|---|
| **Localhost (`127.0.0.1`)** | Your very own computer (nothing goes over the internet!) | Your own kitchen table at home |
| **Port (`8080`)** | The specific counter window number where the server listens | Deli Counter Window #8080 |
| **HTTP Request** | The order your browser sends to the server | Writing *"1 turkey sandwich, no mustard"* on an order slip |
| **HTTP Response** | The answer the server sends back to your browser | Getting your sandwich + receipt handed back |
| **JSON** | A super neat way to pack data using `"label": "value"` pairs | A grocery receipt where every item has a name and a number |
| **stdin (Standard Input)** | Fake keyboard typing fed into a program when it asks a question | Filling out the answers on a school worksheet before turning it in |

---

## 2. How Does the Code Training Model Think? (Study Flashcards & Mad Libs)

Behind our web server sits your trained model inside `C:\Users\zcstr\traingguf\code-training`:
- **`code-model.gguf`** is the model's **brain** (a compact file created when `codegen.exe train` studied `examples/functions.go`).
- **`codegen.exe`** is the **helper program** that reads that brain and writes Go code.

The model works in **three clever ways**:

### Trick A: Picking the Best Matching Recipe (Like Study Flashcards)
During training, the model studied labeled Go functions. Every word you type **votes** for which function fits best!
- If you type `"average my three grades"`, the words **average**, **three**, and **grades** all vote strongly for `averageOfThree` (around 99% confident!).
- It also knows **word families** (like a thesaurus): `add`, `adds`, `adding`, `plus`, and `sum` belong to the same family, so you don't have to guess one exact magic word!
- Small glue words like `please`, `can`, `you`, `a`, `the` are ignored so you can talk naturally.

### Trick B: Filling in the Blanks (Like Mad Libs!)
Some functions have **blanks** for numbers or text:
- If you say `"count to 10"`, it counts 1 to 10.
- If you say `"count from 5 to 15"`, it fills in the blanks with `5` and `15`!
- If you say `"draw a star triangle 6 rows tall"`, it fills in `6` rows!

### Trick C: Building Brand-New Programs From Quotes (Like LEGO Bricks!)
Whenever you put words inside **double quotes** (`"..."`), the model switches into **builder mode** and snaps small Go code pieces together in order!
- `say "Homework done!" 3 times` → uses `sayTimes("Homework done!", 3)`
- `print "Apples:" 12` → prints `Apples: 12`
- `print "Total:" 12 plus 30` → computes `add(12, 30)` and prints `Total: 42`
- `ask "Favorite fruit?" then say "Yum," with the answer` → asks a question, remembers what you typed, and replies with it!

And if you write **multiple lines** in the chat box (using `Shift + Enter`), the model chains all of your lines into **one single Go program**!

---

## 3. Tour of the Webpage (Every Button & Window Explained)

When you open `http://127.0.0.1:8080`, the screen is split into **two main windows** plus a **top toolbar**:

### Top Toolbar
- **Status Badge (Green / Red pill):** Shows whether `code-model.gguf` is found and ready, its file size, and which version of Go is installed. Think of it like the green "OPEN" sign in a store window.
- **Triggers button:** Opens a searchable dictionary of every word the model reacts to and which Go function each word points to.
- **Words button:** Shows the model's word families (which different spellings count as the same word).
- **Score button:** Gives the model a big pop quiz using `requests.txt` and `new-code.txt` (questions it never saw during training!) and shows its percentage grade.
- **Retrain button:** Re-reads `examples/functions.go`, checks that every example compiles and passes tests, and saves a fresh `code-model.gguf`.

### Left Window: Chat Window (Requests & Responses)
- **Auto-test checkbox:** When checked, every program the model writes is automatically tested using `go test`!
- **Auto-run checkbox:** When checked, every program is also compiled and executed automatically so you immediately see its output!
- **Clear button:** Clears the chat history and brings back the clickable starter prompt chips.
- **Response Cards:** Every reply from the model shows:
  1. **Match & Plan Log** (in blue monospace) — tells you *why* the model chose that function (e.g., `gradeLetter, 99% match`) or which LEGO pieces it snapped together.
  2. **Status Pills** — green `Tests: PASS` or `Run: OK` badges (or red if something failed), plus an `Interactive` badge if the program asks for keyboard input.
  3. **`main.go` and `main_test.go` tabs** — inspect the generated program and its automated test, with a **Copy** button.
  4. **Inline Program Output** — quick preview of what the program printed.
  5. **Action Buttons (`Test`, `Run`, `Open in Process Window`)** — send any older chat message back into the right-hand Process Window at any time!
- **Chat Input Box:**
  - Press **Enter** to send your request.
  - Press **Shift + Enter** to add a second line and combine multiple steps into one program.
  - You can also type `triggers`, `triggers grade`, `words`, or `score` right inside the chat box!

### Right Window: Process Window
This window has two tabs at the top:

#### Tab 1: Code & Process
- **Editable `main.go` and `main_test.go`:** You can tweak the generated Go code yourself — for example, change `"Hello"` to `"Go Eagles!"` or change a number — and run it again!
- **Program Input (`stdin`) Box:**
  - Many school and grocery programs ask questions (like *"Enter your test score:"* or *"Enter price:"*).
  - Because a webpage can't pause a terminal waiting for live typing, you type the answers here **one per line** before clicking **Run Program**.
  - **Helpful trick:** Whenever the model generates an interactive program, our server automatically reads the sample answers out of `main_test.go` and pre-fills this box for you! Change them to any numbers or words you want and click **Run Program**.
- **Run Tests / Run Program / Test & Run buttons:**
  - **Run Tests:** Runs `go test -v` to verify the code passes every check.
  - **Run Program:** Compiles `main.go` and executes it with whatever you put in the `stdin` box.
  - **Test & Run:** Runs tests first, and if they pass, runs the program.
- **Process Output Console:** Shows the model plan, test results, program output, exit code (`EXIT 0` means no errors!), and how many milliseconds each step took.

#### Tab 2: Req/Res Log
- Records every single HTTP request your browser sent to the server and every raw JSON response that came back, along with HTTP status codes (`200` = success!) and timings in milliseconds.
- Click **"Request Payload"** or **"Response JSON"** on any entry to peek inside the exact messages!

---

## 4. School Examples to Try in Chat

Try typing (or copy-pasting) these into the Chat Window:

### Example 1: Report Card Letter Grade
- **Type in Chat:** `ask for my score and tell me my grade`
- **What happens:** The model picks `gradeLetter`. Because the program asks for a score, the **stdin** box automatically fills with a sample score.
- **Try experimenting:** Change the number in the **stdin** box to `95`, then click **Run Program** → you get an `A`! Change it to `72` → you get a `C`!

### Example 2: Average of Three Quiz Scores
- **Type in Chat:** `average my three grades`
- **What happens:** The model picks `averageOfThree`.
- **Try experimenting:** Put three quiz scores in the **stdin** box (one per line):
  ```text
  80
  90
  100
  ```
  Click **Run Program** and watch it calculate the average (`90`)!

### Example 3: Counting Gym Class Laps
- **Type in Chat:** `count "Lap" 5 times`
- **What happens:** Because `"Lap"` is in double quotes, the model builds brand-new code using `sayCounted("Lap", 5)` and prints:
  ```text
  1 Lap
  2 Lap
  3 Lap
  4 Lap
  5 Lap
  ```

### Example 4: Multiplication Table Practice
- **Type in Chat:** `print the times table for a number`
- **What happens:** The model picks `printTimesTable`.
- **Try experimenting:** Type `7` in the **stdin** box and click **Run Program** to print the 7 times table!

### Example 5: Multi-Step Classroom Welcome (Use Shift + Enter!)
Type these 3 lines together in the chat box (press `Shift + Enter` after line 1 and line 2, then `Enter` on line 3):
```text
say "Welcome to 7th Grade Science!"
ask "What is your name?" then say "Glad you are here," with the answer
print "Lab Table:" 4
```
In the **stdin** box, type your name (like `Jordan`) and click **Run Program**!

---

## 5. Grocery Store Examples to Try in Chat

### Example 1: Cash Register Change Calculator
- **Type in Chat:** `how much change do I get at the shop`
- **What happens:** The model picks `changeDue`, which asks for the item price and how much money the customer paid.
- **Try experimenting:** Put these two lines in the **stdin** box (price `$14`, paid with a `$20` bill):
  ```text
  14
  20
  ```
  Click **Run Program** → it calculates `$6` change!

### Example 2: Adding Two Grocery Prices
- **Type in Chat:** `print "Total cost:" 12 plus 30`
- **What happens:** The model builds new code calling `add(12, 30)` and prints:
  ```text
  Total cost: 42
  ```

### Example 3: Grocery Shelf Inventory
- **Type in Chat:** `print "Apples:" 12, "Bananas:" 8`
- **What happens:** The model chains two pieces together and prints both counts cleanly!

### Example 4: Splitting Snacks Among Friends
- **Type in Chat:** `print "Snacks per friend:" 24 divided by 6`
- **What happens:** Uses `divide(24, 6)` and prints `Snacks per friend: 4`.
- **Or try the interactive version:** `share a number of sweets between some children` (picks `divideTwoNumbers`, which also tells you how many are left over!).

### Example 5: Mini Grocery Store Receipt (Multi-Line!)
Use `Shift + Enter` between lines:
```text
say "=== Corner Market Receipt ==="
print "Milk ($):" 4
print "Cereal ($):" 5
print "Total ($):" 4 plus 5
say "Thank you for shopping!"
```
Watch it generate one complete Go receipt program, pass its tests, and print the receipt!

---

## 6. How Requests & Responses Travel (All 7 API Endpoints Explained)

Think of API endpoints like **different buttons on a store intercom**. Each URL does one specific job:

| Endpoint | Method | What It Does (Plain English) |
|---|---|---|
| `/` | `GET` | Hands your browser the webpage (`index.html`, `style.css`, `app.js`). |
| `/api/status` | `GET` | Checks if `codegen.exe` and `code-model.gguf` exist and reports model size & Go version. |
| `/api/chat` | `POST` | Takes your chat prompt, asks `codegen.exe` to generate `main.go` and `main_test.go`, and optionally runs tests and the program. |
| `/api/process` | `POST` | Takes Go code + test code + `stdin` from the Process Window and runs `test`, `run`, or `test_and_run`. |
| `/api/triggers?q=...` | `GET` | Asks `codegen.exe triggers` which words lead to which functions (optionally filtered by `q`). |
| `/api/words?q=...` | `GET` | Asks `codegen.exe words` for the model's word families. |
| `/api/score` | `POST` | Runs `codegen.exe score` to grade the model on `requests.txt` and `new-code.txt`. |
| `/api/train` | `POST` | Runs `codegen.exe train` to rebuild `code-model.gguf` from `examples/functions.go`. |

### Example Request & Response for `/api/chat`

When you type `print "Apples:" 12` and click Send, your browser sends this JSON **Request**:
```json
{
  "prompt": "print \"Apples:\" 12",
  "autoTest": true,
  "autoRun": true
}
```

And the Go web server sends back a JSON **Response** like this:
```json
{
  "kind": "code",
  "requests": ["print \"Apples:\" 12"],
  "planLog": "\"print \\\"Apples:\\\" 12\" -> new code, one piece for each text: sayTextNumber \"Apples:\" 12",
  "code": "package main\n\nimport \"fmt\"\n\nfunc main() {\n\tfmt.Println(\"Apples:\", 12)\n}\n",
  "testCode": "...",
  "needsInput": false,
  "testResult": { "ok": true, "exitCode": 0, "output": "PASS\n...", "durationMs": 450 },
  "runResult": { "ok": true, "exitCode": 0, "output": "Apples: 12\n", "durationMs": 320 },
  "durationMs": 790
}
```

---

## 7. Safety Rules: Scratch Paper & Timers

Running code that a model just wrote needs two important safety rules:

1. **Isolated Scratch Paper (`os.MkdirTemp`):**
   Every time you click **Run Tests** or **Run Program**, the server creates a brand-new temporary folder (like grabbing a fresh sheet of scratch paper in math class), puts `go.mod`, `main.go`, and `main_test.go` inside, runs them, and throws the scratch paper away (`defer os.RemoveAll`) when finished!
   - Why? So running two programs never overwrites your `traingguf\code-training\generated` folder or mixes files together.

2. **Automatic Timers (`context.WithTimeout`):**
   - Running a generated program has a **10-second timer**.
   - Running `go test` has a **20-second timer**.
   - Why? Imagine you write a loop that repeats forever, or a program keeps asking for more `stdin` lines than you gave it. Instead of freezing your server forever, the timer stops it cleanly and tells you it timed out!

3. **Training Lock (`sync.RWMutex`):**
   - Think of this like a librarian putting up a *"Restocking Shelves — Be Right Back"* sign.
   - Many chat requests can read `code-model.gguf` at the exact same time, **except** while **Retrain** is overwriting `code-model.gguf`, when requests briefly wait their turn so nobody reads a half-written file.

---

## 8. Every Setup, Verify, and Run Script Explained

We provide scripts for **Windows Command Prompt (`.bat`)**, **Windows PowerShell (`.ps1`)**, and **Git Bash / macOS / Linux (`.sh`)** so you can use whichever terminal you like best!

### Setup Scripts (`setup.bat`, `setup.ps1`, `setup.sh`)
Think of setup like **setting up your backpack before the first day of school**:
1. Checks that **Go 1.21+** is installed (prints a friendly link if it's missing).
2. Checks that the backend folder `C:\Users\zcstr\traingguf\code-training` exists.
3. Checks for `codegen.exe` — if it's missing, builds it automatically!
4. Checks for `code-model.gguf` — if it's missing, trains it automatically!
5. Runs `go vet .` on our web server to catch common code mistakes.
6. Builds `code-training-web.exe` (with the webpage files embedded inside!).

*Tip for automation:* Run `setup.bat /nopause` so it exits right away without waiting for "Press any key".

### Verification Scripts (`verify.bat`, `verify.ps1`, `verify.sh`)
Think of verification like **double-checking your grocery bag and doing a practice run before opening the store**:
1. Checks Go, `codegen.exe`, and `code-model.gguf`.
2. Runs `go vet .` (static code check).
3. Runs all unit & HTTP tests in `main_test.go` (`go test -v -count=1 ./...`).
4. Rebuilds `code-training-web.exe`.
5. Starts a temporary test server on port `18089` (so it doesn't interfere with port `8080`) and sends real HTTP requests testing:
   - Webpage HTML loads (`GET /`)
   - Status says model is ready (`GET /api/status`)
   - **School prompt:** `average my three grades` (generates code, passes tests, runs!)
   - **School prompt:** `say "Homework done!" 3 times` (prints 3 times!)
   - **Grocery prompt:** `how much change do I get at the shop` (generates code, passes tests, runs!)
   - **Grocery prompt:** `print "Total cost:" 12 plus 30` (prints `Total cost: 42`!)
   - **Trigger lookup:** `GET /api/triggers?q=grade` (finds `gradeLetter`!)
   - **Custom Process Window run:** sends custom quiz grades `85`, `90`, `95` to `/api/process` and verifies the average is calculated!
6. Stops the temporary test server and prints **`ALL VERIFICATION CHECKS PASSED!`**.

*Tip for automation:* Run `verify.bat /nopause` to skip the pause prompt at the end.

### Run Scripts (`run.bat`, `run.ps1`, `run.sh`)
Think of run like **flipping the store sign to OPEN**:
1. Checks Go is installed and builds `code-training-web.exe` if needed.
2. Starts the server at `http://127.0.0.1:8080` (or any custom `-addr` / `-model-dir` you pass in).
3. Keeps running until you press `Ctrl + C`.
