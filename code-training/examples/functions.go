// Training data for the code writer.
//
// Each function with "label:" lines is one example. The labels are the
// requests that should produce that function. Training types the "input:"
// lines into the finished program and checks that it prints the "output:"
// lines, in order.
//
// A "blank:" line names a number or a piece of text in the function that a
// request can change: "count to 20" puts 20 where countUp has 10. Training
// also runs the function with each number at its smallest and largest.
//
// A function with "piece: yes" is a piece. Its lines are written straight
// into main, once for every text in double quotes in a request. That is how
// new programs are written: say "Hi" then ask "Your name?" gives a main with
// two lines that are not stored anywhere. The pieces are at the end of this
// file.
//
// A piece can have a blank for a number next to its text, and its line can
// call a helper that takes inputs: say "Hi" 3 times is written as
// sayTimes("Hi", 3). The helpers sayTimes and sayCounted are with the other
// base helpers, below.
//
// Declarations without labels are the base helpers. They are added to a
// program only when a chosen function uses them.
//
// A helper that gives back a result can have "test:" lines. Each one is a
// call and the result it must give: area(3, 4) = 12. Training runs them.
// They also go into the test program that is written for every program:
// main_test.go, next to main.go.
//
// Your editor may mark these functions as unused. That is expected: the
// trainer copies them into programs.
package examples

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

// keyboard reads what the user types.
var keyboard = bufio.NewReader(os.Stdin)

// ask prints a question and returns the line the user types. The program
// ends if there is nothing left to read.
func ask(question string) string {
	fmt.Print(question)
	line, err := keyboard.ReadString('\n')
	if err != nil && line == "" {
		fmt.Println()
		os.Exit(0)
	}
	return strings.TrimSpace(line)
}

// askNumber asks until the user types a whole number.
func askNumber(question string) int {
	for {
		number, err := strconv.Atoi(ask(question))
		if err == nil {
			return number
		}
		fmt.Println("Please type a whole number, such as 42.")
	}
}

// answer holds the last line the user typed when a piece asked a question.
var answer string

// sayTimes prints a text a number of times. It has two inputs: the text,
// and how many times to print it.
func sayTimes(text string, times int) {
	for count := 1; count <= times; count++ {
		fmt.Println(text)
	}
}

// sayCounted prints a text a number of times and puts the count in front
// of each line, so the lines start with 1, 2, 3 and so on.
func sayCounted(text string, times int) {
	for count := 1; count <= times; count++ {
		fmt.Println(count, text)
	}
}

// add returns the sum of two whole numbers.
//
// test: add(2, 3) = 5
// test: add(0, 0) = 0
// test: add(-4, 9) = 5
func add(a, b int) int {
	return a + b
}

// subtract takes the second number away from the first.
//
// test: subtract(10, 3) = 7
// test: subtract(3, 10) = -7
// test: subtract(5, 5) = 0
func subtract(a, b int) int {
	return a - b
}

// multiply returns the product of two whole numbers.
//
// test: multiply(4, 5) = 20
// test: multiply(7, 0) = 0
// test: multiply(-3, 6) = -18
func multiply(a, b int) int {
	return a * b
}

// divide returns how many times the second number fits into the first.
// The second number must not be 0.
//
// test: divide(20, 4) = 5
// test: divide(7, 2) = 3
// test: divide(0, 9) = 0
func divide(a, b int) int {
	return a / b
}

// remainder returns what is left over when the first number is divided by
// the second. The second number must not be 0.
//
// test: remainder(7, 2) = 1
// test: remainder(20, 4) = 0
// test: remainder(3, 10) = 3
func remainder(a, b int) int {
	return a % b
}

// square returns a number multiplied by itself.
//
// test: square(7) = 49
// test: square(0) = 0
// test: square(-3) = 9
func square(n int) int {
	return n * n
}

// power multiplies a number by itself: power(2, 3) is 2 x 2 x 2.
//
// test: power(2, 10) = 1024
// test: power(10, 3) = 1000
// test: power(3, 1) = 3
// test: power(5, 0) = 1
func power(base, exponent int) int {
	result := 1
	for step := 0; step < exponent; step++ {
		result *= base
	}
	return result
}

// factorial multiplies the whole numbers from 1 up to a number:
// factorial(4) is 1 x 2 x 3 x 4.
//
// test: factorial(5) = 120
// test: factorial(1) = 1
// test: factorial(0) = 1
// test: factorial(10) = 3628800
func factorial(n int) int {
	result := 1
	for number := 2; number <= n; number++ {
		result *= number
	}
	return result
}

// largest returns the bigger of two whole numbers.
//
// test: largest(3, 9) = 9
// test: largest(9, 3) = 9
// test: largest(-2, -8) = -2
// test: largest(4, 4) = 4
func largest(a, b int) int {
	if a > b {
		return a
	}
	return b
}

// average returns the mean of three whole numbers.
//
// test: average(4, 8, 9) = 7
// test: average(70, 80, 90) = 80
// test: average(1, 2, 6) = 3
// test: average(0, 0, 0) = 0
func average(a, b, c int) float64 {
	return float64(a+b+c) / 3
}

// area returns the area of a rectangle.
//
// test: area(3, 4) = 12
// test: area(5, 1) = 5
// test: area(0, 9) = 0
func area(width, height int) int {
	return width * height
}

// perimeter returns the distance around a rectangle.
//
// test: perimeter(3, 4) = 14
// test: perimeter(1, 1) = 4
// test: perimeter(10, 0) = 20
func perimeter(width, height int) int {
	return 2 * (width + height)
}

// percentOf returns a percentage of an amount: percentOf(20, 50) is 20
// percent of 50.
//
// test: percentOf(20, 50) = 10
// test: percentOf(50, 9) = 4.5
// test: percentOf(100, 7) = 7
// test: percentOf(0, 80) = 0
func percentOf(percent, amount float64) float64 {
	return percent * amount / 100
}

// sumBetween adds the whole numbers from a first number up to a last
// number.
//
// test: sumBetween(1, 10) = 55
// test: sumBetween(1, 100) = 5050
// test: sumBetween(5, 5) = 5
// test: sumBetween(3, 2) = 0
func sumBetween(first, last int) int {
	total := 0
	for number := first; number <= last; number++ {
		total += number
	}
	return total
}

// isPrime reports whether a number is prime: it can be divided by 1 and by
// itself, and by nothing else.
//
// test: isPrime(7) = true
// test: isPrime(9) = false
// test: isPrime(2) = true
// test: isPrime(1) = false
// test: isPrime(97) = true
func isPrime(n int) bool {
	if n < 2 {
		return false
	}
	for divisor := 2; divisor*divisor <= n; divisor++ {
		if n%divisor == 0 {
			return false
		}
	}
	return true
}

// isLeapYear reports whether a year has 366 days.
//
// test: isLeapYear(2024) = true
// test: isLeapYear(2023) = false
// test: isLeapYear(1900) = false
// test: isLeapYear(2000) = true
func isLeapYear(year int) bool {
	return year%4 == 0 && (year%100 != 0 || year%400 == 0)
}

// letterGrade turns a score out of 100 into a letter.
//
// test: letterGrade(95) = "A"
// test: letterGrade(90) = "A"
// test: letterGrade(85) = "B"
// test: letterGrade(72) = "C"
// test: letterGrade(65) = "D"
// test: letterGrade(40) = "F"
func letterGrade(score int) string {
	switch {
	case score >= 90:
		return "A"
	case score >= 80:
		return "B"
	case score >= 70:
		return "C"
	case score >= 60:
		return "D"
	}
	return "F"
}

// sayHello prints a greeting.
//
// label: say hello
// label: print hello world
// label: write a hello world program
// label: show a greeting on the screen
// label: display a welcome message
// blank: "Hello, world!"
// output: Hello, world!
func sayHello() {
	fmt.Println("Hello, world!")
}

// countUp prints the whole numbers from a first number up to a last
// number, one per line.
//
// label: count from 1 to 10
// label: print the numbers one to ten
// label: show a list of numbers from 1 up to 10
// label: count to ten
// label: counting numbers
// blank: 1
// blank: 10
// output: 1
// output: 10
func countUp() {
	for number := 1; number <= 10; number++ {
		fmt.Println(number)
	}
}

// printTriangle draws a triangle of stars, one more star on each row.
//
// label: print a triangle of stars
// label: draw a triangle made of stars
// label: show a star pattern
// label: print a pyramid shape with asterisks
// blank: 5 min 1 max 40
// output: *
// output: *****
func printTriangle() {
	for row := 1; row <= 5; row++ {
		fmt.Println(strings.Repeat("*", row))
	}
}

// showDateAndTime prints today's date and the current time.
//
// label: print the current date and time
// label: show what time it is now
// label: display today's date
// label: what is the time
// label: tell me the date
// output: Today is
// output: The time is
func showDateAndTime() {
	now := time.Now()
	fmt.Println("Today is", now.Format("Monday, 2 January 2006"))
	fmt.Println("The time is", now.Format("15:04"))
}

// greetByName asks for a name and says hello to that person.
//
// label: ask for a name and say hello
// label: greet the user by name
// label: read the user's name and print a greeting
// label: what is your name
// label: ask who the person is and welcome them
// input: Ada
// output: Hello, Ada!
func greetByName() {
	name := ask("What is your name? ")
	fmt.Printf("Hello, %s!\n", name)
}

// addTwoNumbers asks for two whole numbers and prints their sum.
//
// label: ask for two numbers and print their sum
// label: add two numbers typed by the user
// label: read two numbers and show the total
// label: sum of two numbers
// label: adding numbers together
// input: 3
// input: 4
// output: 3 + 4 = 7
func addTwoNumbers() {
	first := askNumber("First number: ")
	second := askNumber("Second number: ")
	fmt.Printf("%d + %d = %d\n", first, second, first+second)
}

// printTimesTable asks for a number and prints its times table up to 10.
//
// label: ask for a number and print its times table
// label: show the multiplication table for a number
// label: multiply a number by 1 to 10
// label: print a times table
// label: times table up to ten
// input: 7
// output: 7 x 1 = 7
// output: 7 x 10 = 70
func printTimesTable() {
	number := askNumber("Which times table? ")
	for step := 1; step <= 10; step++ {
		fmt.Printf("%d x %d = %d\n", number, step, number*step)
	}
}

// checkEvenOrOdd asks for a whole number and says whether it is even or odd.
//
// label: ask for a number and say if it is even or odd
// label: check whether a number is even
// label: is the number odd or even
// label: tell me if a number is odd
// input: 9
// output: 9 is odd
func checkEvenOrOdd() {
	number := askNumber("Type a whole number: ")
	if number%2 == 0 {
		fmt.Println(number, "is even.")
	} else {
		fmt.Println(number, "is odd.")
	}
}

// reverseText asks for some text and prints it backwards.
//
// label: ask for a word and print it backwards
// label: reverse the text the user types
// label: read a sentence and show it in reverse
// label: spell a word backwards
// input: hello
// output: olleh
func reverseText() {
	letters := []rune(ask("Type some text: "))
	for left, right := 0, len(letters)-1; left < right; left, right = left+1, right-1 {
		letters[left], letters[right] = letters[right], letters[left]
	}
	fmt.Println(string(letters))
}

// countWords asks for a sentence and prints how many words it has.
//
// label: ask for a sentence and count the words
// label: count how many words the user types
// label: read a line of text and print the number of words
// label: word count
// input: the quick brown fox
// output: Number of words: 4
func countWords() {
	sentence := ask("Type a sentence: ")
	fmt.Println("Number of words:", len(strings.Fields(sentence)))
}

// convertCelsius asks for a temperature in Celsius and prints it in Fahrenheit.
//
// label: convert celsius to fahrenheit
// label: ask for a temperature and convert it to fahrenheit
// label: change degrees celsius into fahrenheit
// label: temperature converter
// input: 100
// output: 212.0°F
func convertCelsius() {
	celsius, err := strconv.ParseFloat(ask("Temperature in Celsius: "), 64)
	if err != nil {
		fmt.Println("That is not a number.")
		return
	}
	fmt.Printf("%.1f°C is %.1f°F\n", celsius, celsius*9/5+32)
}

// echoUntilQuit repeats every line the user types until they type quit.
//
// label: repeat what the user types until they type quit
// label: echo every line back
// label: keep reading lines and print each one
// label: copy my input to the screen until I say stop
// input: hello
// input: quit
// output: You typed: hello
// output: Goodbye!
func echoUntilQuit() {
	for {
		line := ask("Type something (or quit): ")
		if line == "quit" {
			fmt.Println("Goodbye!")
			return
		}
		fmt.Println("You typed:", line)
	}
}

// subtractTwoNumbers asks for two whole numbers and prints the difference.
//
// label: ask for two numbers and print the difference
// label: subtract one number from another
// label: take a number away from another number
// label: difference between two numbers
// label: subtracting numbers
// input: 10
// input: 3
// output: 10 - 3 = 7
func subtractTwoNumbers() {
	first := askNumber("First number: ")
	second := askNumber("Number to take away: ")
	fmt.Printf("%d - %d = %d\n", first, second, subtract(first, second))
}

// multiplyTwoNumbers asks for two whole numbers and prints their product.
//
// label: ask for two numbers and print their product
// label: multiply two numbers typed by the user
// label: read two numbers and show the product
// label: product of two numbers
// label: the product of two numbers typed in
// input: 6
// input: 7
// output: 6 x 7 = 42
func multiplyTwoNumbers() {
	first := askNumber("First number: ")
	second := askNumber("Second number: ")
	fmt.Printf("%d x %d = %d\n", first, second, multiply(first, second))
}

// divideTwoNumbers asks for two whole numbers and prints how many times the
// second fits into the first, and what is left over.
//
// label: ask for two numbers and divide the first by the second
// label: divide one number by another
// label: division with a remainder
// label: share a number equally between people
// label: quotient and remainder of two numbers
// input: 17
// input: 5
// output: 17 divided by 5 is 3, with 2 left over
func divideTwoNumbers() {
	total := askNumber("Number to divide: ")
	parts := askNumber("Divide it by: ")
	if parts == 0 {
		fmt.Println("A number cannot be divided by 0.")
		return
	}
	fmt.Printf("%d divided by %d is %d, with %d left over\n", total, parts, divide(total, parts), remainder(total, parts))
}

// findLargest asks for three whole numbers and prints the largest.
//
// label: ask for three numbers and print the largest
// label: find the biggest of three numbers
// label: pick the largest of three numbers
// label: maximum of three numbers
// label: show the highest number the user types
// input: 4
// input: 9
// input: 2
// output: The largest is 9
func findLargest() {
	first := askNumber("First number: ")
	second := askNumber("Second number: ")
	third := askNumber("Third number: ")
	fmt.Println("The largest is", largest(largest(first, second), third))
}

// averageOfThree asks for three scores and prints their average.
//
// label: ask for three numbers and print the average
// label: average of three test scores
// label: work out the mean of three numbers
// label: find my average grade
// label: the mean of my scores
// input: 70
// input: 80
// input: 90
// output: The average is 80.0
func averageOfThree() {
	first := askNumber("First score: ")
	second := askNumber("Second score: ")
	third := askNumber("Third score: ")
	fmt.Printf("The average is %.1f\n", average(first, second, third))
}

// rectangleArea asks for the sides of a rectangle and prints its area and
// the distance around it.
//
// label: ask for the width and height and print the area
// label: area of a rectangle
// label: work out the area and perimeter of a room
// label: how big is a rectangle
// label: rectangle calculator
// input: 3
// input: 4
// output: Area: 12
// output: Perimeter: 14
func rectangleArea() {
	width := askNumber("Width: ")
	height := askNumber("Height: ")
	fmt.Println("Area:", area(width, height))
	fmt.Println("Perimeter:", perimeter(width, height))
}

// squareNumber asks for a whole number and prints its square.
//
// label: ask for a number and print its square
// label: square a number
// label: the square of a number
// label: multiply a number by itself
// label: what is a number squared
// input: 7
// output: 7 squared is 49
func squareNumber() {
	number := askNumber("Type a whole number: ")
	fmt.Printf("%d squared is %d\n", number, square(number))
}

// factorialOf asks for a whole number and prints its factorial.
//
// label: ask for a number and print its factorial
// label: factorial of a number
// label: work out a factorial
// label: find the factorial of a whole number
// input: 5
// output: 5! = 120
func factorialOf() {
	number := askNumber("Type a whole number from 0 to 20: ")
	if number < 0 || number > 20 {
		fmt.Println("That number is outside 0 to 20.")
		return
	}
	fmt.Printf("%d! = %d\n", number, factorial(number))
}

// checkPrime asks for a whole number and says whether it is a prime number.
//
// label: ask for a number and say if it is prime
// label: check whether a number is a prime number
// label: is the number prime
// label: prime number checker
// input: 7
// output: 7 is a prime number.
func checkPrime() {
	number := askNumber("Type a whole number: ")
	if isPrime(number) {
		fmt.Println(number, "is a prime number.")
	} else {
		fmt.Println(number, "is not a prime number.")
	}
}

// countDown prints the whole numbers from a first number down to a last
// number, one per line.
//
// label: count down from 10 to 1
// label: print a countdown from 10 to 1
// label: count down to 1
// label: countdown
// label: counting down
// label: count backwards from 10 to 1
// blank: 1
// blank: 10
// output: 10
// output: 1
func countDown() {
	for number := 10; number >= 1; number-- {
		fmt.Println(number)
	}
}

// changeDue asks what something costs and how much was paid, and prints the
// change.
//
// label: ask for the price and the money paid and print the change
// label: work out the change at the shop
// label: how much change do I get back
// label: change from a purchase
// label: shop till that gives change
// input: 13
// input: 20
// output: Your change is 7
func changeDue() {
	price := askNumber("Price: ")
	paid := askNumber("Money paid: ")
	if paid < price {
		fmt.Println("That is not enough money. You still owe", subtract(price, paid))
		return
	}
	fmt.Println("Your change is", subtract(paid, price))
}

// gradeLetter asks for a test score and prints the letter grade.
//
// label: ask for a test score and print the letter grade
// label: turn a score into a grade
// label: what grade is my score
// label: letter grade for a test
// label: grade calculator for school
// input: 85
// output: Your grade is B
func gradeLetter() {
	score := askNumber("Score out of 100: ")
	fmt.Println("Your grade is", letterGrade(score))
}

// checkLeapYear asks for a year and says whether it is a leap year.
//
// label: ask for a year and say if it is a leap year
// label: check whether a year is a leap year
// label: is it a leap year
// label: leap year checker
// input: 2024
// output: 2024 is a leap year.
func checkLeapYear() {
	year := askNumber("Year: ")
	if isLeapYear(year) {
		fmt.Println(year, "is a leap year.")
	} else {
		fmt.Println(year, "is not a leap year.")
	}
}

// sumUpTo adds the whole numbers from a first number up to a last number
// and prints the total.
//
// label: sum of all the numbers from 1 to 100
// label: total of all the numbers 1 to 100
// label: add every number from 1 to 100
// label: all the numbers from 1 to 100 added up
// blank: 1
// blank: 100
// output: from 1 to 100
// output: add up to 5050
func sumUpTo() {
	first, last := 1, 100
	fmt.Println("The numbers from", first, "to", last, "add up to", sumBetween(first, last))
}

// sayText prints one line of text.
//
// piece: yes
// label: say "Hello"
// label: print "Hello"
// label: show "Hello" on the screen
// label: display the message "Hello"
// label: write the line "Hello"
// label: tell the user "Hello"
// label: echo "Hello"
// blank: "Hello"
// output: Hello
func sayText() {
	fmt.Println("Hello")
}

// askText asks a question, waits for the user to type a line, and remembers
// it as the answer.
//
// piece: yes
// label: ask "What is your name?"
// label: ask the user "What is your name?"
// label: ask the question "What is your name?"
// label: prompt the user with "What is your name?"
// label: get the user's reply to "What is your name?"
// blank: "What is your name?"
// input: Ada
// output: What is your name?
func askText() {
	answer = ask("What is your name?" + " ")
}

// sayAnswer prints a text followed by the last answer the user typed.
//
// piece: yes
// label: say "Hello," with the answer
// label: say "Hello," and the answer
// label: print "Hello," and what they answered
// label: show "Hello," followed by the answer
// label: answer back with "Hello,"
// blank: "Hello,"
// output: Hello,
func sayAnswer() {
	fmt.Println("Hello,", answer)
}

// sayTextTimes prints a text a number of times. Its line is a call with two
// inputs, and both come from the request.
//
// piece: yes
// label: say "Hello" 3 times
// label: print "Hello" 3 times
// label: repeat "Hello" 3 times
// label: show "Hello" 3 times
// label: write the line "Hello" 3 times
// label: "Hello" 3 times
// label: 3 times say "Hello"
// blank: "Hello"
// blank: 3 min 1
// output: Hello
// output: Hello
// output: Hello
func sayTextTimes() {
	sayTimes("Hello", 3)
}

// sayTextCounted prints a text a number of times with the count in front of
// each line.
//
// piece: yes
// label: count "Hello" 3 times
// label: say "Hello" 3 times with the count
// label: print "Hello" 3 times and number each line
// label: number the lines and print "Hello" 3 times
// label: show "Hello" 3 times with a count in front
// label: print "Hello" 3 times and count each one
// label: print "Hello" 3 times numbered
// blank: "Hello"
// blank: 3 min 1
// output: 1 Hello
// output: 2 Hello
// output: 3 Hello
func sayTextCounted() {
	sayCounted("Hello", 3)
}

// sayTextNumber prints a text followed by a number from the request.
//
// piece: yes
// label: print "Total:" 5
// label: say "Total:" and the number 5
// label: show "Total:" with the number 5
// label: print "Total:" followed by 5
// label: write "Total:" then the value 5
// label: display "Total:" and 5
// blank: "Total:"
// blank: 5 max 1000000
// output: Total: 5
func sayTextNumber() {
	fmt.Println("Total:", 5)
}

// sayAnswerTimes prints a text and the last answer the user typed, a number
// of times. The first input of sayTimes is put together from the text and
// the answer.
//
// piece: yes
// label: say "Hello," with the answer 3 times
// label: say "Hello," and the answer 3 times
// label: print "Hello," and what they answered 3 times
// label: repeat "Hello," with the answer 3 times
// label: show "Hello," followed by the answer 3 times
// blank: "Hello,"
// blank: 3 min 1
// output: Hello,
// output: Hello,
// output: Hello,
func sayAnswerTimes() {
	sayTimes("Hello,"+" "+answer, 3)
}

// sayTextSum prints a text and the sum of two numbers from the request.
// Its line calls add, a helper that gives back a result.
//
// piece: yes
// label: print "Sum:" 2 plus 3
// label: say "Sum:" and add 2 and 3
// label: show "Sum:" 2 + 3
// label: print "Sum:" the sum of 2 and 3
// label: write "Sum:" and add 2 to 3
// blank: "Sum:"
// blank: 2 max 1000000
// blank: 3 max 1000000
// output: Sum:
// output: 5
func sayTextSum() {
	fmt.Println("Sum:", add(2, 3))
}

// sayTextDifference prints a text and the first number of the request with
// the second taken away.
//
// piece: yes
// label: print "Left:" 10 minus 3
// label: say "Left:" and subtract 3 from 10
// label: show "Left:" 10 - 3
// label: print "Left:" the difference between 10 and 3
// label: say "Left:" 10 take away 3
// blank: "Left:"
// blank: 10 max 1000000
// blank: 3 max 1000000
// output: Left:
// output: 7
func sayTextDifference() {
	fmt.Println("Left:", subtract(10, 3))
}

// sayTextProduct prints a text and two numbers of the request multiplied.
//
// piece: yes
// label: print "Product:" 4 x 5
// label: say "Product:" and multiply 4 by 5
// label: show "Product:" the product of 4 and 5
// label: print "Product:" 4 multiplied by 5
// label: write "Product:" 4 times 5
// blank: "Product:"
// blank: 4
// blank: 5
// output: Product:
// output: 20
func sayTextProduct() {
	fmt.Println("Product:", multiply(4, 5))
}

// sayTextQuotient prints a text and how many times the second number of the
// request fits into the first.
//
// piece: yes
// label: print "Each:" 20 divided by 4
// label: say "Each:" and divide 20 by 4
// label: show "Each:" 20 shared between 4
// label: print "Each:" the quotient of 20 and 4
// blank: "Each:"
// blank: 20 max 1000000
// blank: 4 min 1
// output: Each:
// output: 5
func sayTextQuotient() {
	fmt.Println("Each:", divide(20, 4))
}

// sayTextSquare prints a text and the square of a number from the request.
//
// piece: yes
// label: print "Square:" 7 squared
// label: say "Square:" and square 7
// label: show "Square:" the square of 7
// label: print "Square:" 7 multiplied by itself
// blank: "Square:"
// blank: 7
// output: Square:
// output: 49
func sayTextSquare() {
	fmt.Println("Square:", square(7))
}

// sayTextPower prints a text and one number of the request raised to the
// power of another.
//
// piece: yes
// label: print "Power:" 2 to the power of 10
// label: say "Power:" 2 raised to the power 10
// label: show "Power:" 2 to the power 10
// label: print "Power:" and raise 2 to the power of 10
// blank: "Power:"
// blank: 2 max 10
// blank: 10 max 10
// output: Power:
// output: 1024
func sayTextPower() {
	fmt.Println("Power:", power(2, 10))
}

// sayTextFactorial prints a text and the factorial of a number from the
// request.
//
// piece: yes
// label: print "Ways:" the factorial of 5
// label: say "Ways:" 5 factorial
// label: show "Ways:" and work out the factorial of 5
// label: print "Ways:" factorial 5
// blank: "Ways:"
// blank: 5 max 20
// output: Ways:
// output: 120
func sayTextFactorial() {
	fmt.Println("Ways:", factorial(5))
}

// sayTextArea prints a text and the area of a rectangle whose sides are in
// the request.
//
// piece: yes
// label: print "Area:" of a 3 by 4 rectangle
// label: say "Area:" and the area of a room 3 by 4
// label: show "Area:" the area 3 by 4
// label: print "Area:" for a rectangle 3 wide and 4 high
// blank: "Area:"
// blank: 3
// blank: 4
// output: Area:
// output: 12
func sayTextArea() {
	fmt.Println("Area:", area(3, 4))
}

// sayTextLargest prints a text and the bigger of two numbers from the
// request. The result is one of the two numbers, so it is not in an output
// line: the test lines of largest check it.
//
// piece: yes
// label: print "Biggest:" of 3 and 9
// label: say "Biggest:" the larger of 3 and 9
// label: show "Biggest:" the largest of 3 and 9
// label: print "Biggest:" the maximum of 3 and 9
// blank: "Biggest:"
// blank: 3 max 1000000
// blank: 9 max 1000000
// output: Biggest:
func sayTextLargest() {
	fmt.Println("Biggest:", largest(3, 9))
}

// sayTextAverage prints a text and the average of three numbers from the
// request.
//
// piece: yes
// label: print "Average:" of 4 8 and 9
// label: say "Average:" the average of 4 and 8 and 9
// label: show "Average:" the mean of 4 8 9
// label: print "Average:" and work out the average of 4 8 and 9
// blank: "Average:"
// blank: 4
// blank: 8
// blank: 9
// output: Average:
// output: 7
func sayTextAverage() {
	fmt.Println("Average:", average(4, 8, 9))
}

// sayTextPercent prints a text and a percentage of an amount. Both numbers
// come from the request.
//
// piece: yes
// label: print "Tip:" 20 percent of 50
// label: say "Tip:" and work out 20 percent of 50
// label: show "Tip:" 20 % of 50
// label: print "Tip:" 20 per cent of 50
// blank: "Tip:"
// blank: 20 max 100
// blank: 50 max 1000000
// output: Tip:
// output: 10
func sayTextPercent() {
	fmt.Println("Tip:", percentOf(20, 50))
}
