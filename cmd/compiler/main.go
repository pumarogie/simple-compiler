package main

import (
	"fmt"

	"github.com/phillips/simple-compiler/internal/evaluator"
	"github.com/phillips/simple-compiler/internal/lexer"
	"github.com/phillips/simple-compiler/internal/parser"
)

func main() {
	// Comprehensive example showcasing all features
	input := `
		// String support
		greeting = "Hello, " + "World!";
		print(greeting);
		print("Length of greeting: ");
		print(length(greeting));

		// Functions with closures
		function add(x, y) {
			return x + y
		}

		function makeAdder(x) {
			return function(y) { return x + y }
		}

		result = add(10, 20);
		print("10 + 20 = ");
		print(result);

		addFive = makeAdder(5);
		print("5 + 10 = ");
		print(addFive(10));

		// Recursive functions
		function factorial(n) {
			if (n <= 1) {
				return 1
			} else {
				return n * factorial(n - 1)
			}
		}

		print("Factorial of 5: ");
		print(factorial(5));

		// Arrays
		numbers = [1, 2, 3, 4, 5];
		print("Array: ");
		print(numbers);
		print("First element: ");
		print(numbers[0]);
		print("Length of array: ");
		print(length(numbers));

		// Array iteration
		sum = 0;
		i = 0;
		while (i < length(numbers)) {
			sum = sum + numbers[i];
			i = i + 1
		};
		print("Sum of array elements: ");
		print(sum);

		// Hash maps
		person = {
			"name": "Alice",
			"age": 30,
			"city": "New York"
		};

		print("Person name: ");
		print(person["name"]);
		print("Person age: ");
		print(person["age"]);

		// Mixed data structures
		data = {
			"users": [
				{"name": "Bob", "id": 1},
				{"name": "Carol", "id": 2}
			],
			"count": 2
		};

		print("First user: ");
		users = data["users"];
		firstUser = users[0];
		print(firstUser["name"]);

		// String comparisons
		str1 = "apple";
		str2 = "banana";
		print("apple < banana: ");
		print(str1 < str2);

		// Anonymous functions
		multiply = function(x, y) { return x * y };
		print("3 * 4 = ");
		print(multiply(3, 4));

		// Higher-order functions
		function applyTwice(f, x) {
			return f(f(x))
		}

		double = function(n) { return n * 2 };
		print("Double 5 twice: ");
		print(applyTwice(double, 5));

		// Control flow with new types
		scores = [85, 92, 78, 95, 88];
		highScores = 0;
		j = 0;
		while (j < length(scores)) {
			if (scores[j] >= 90) {
				highScores = highScores + 1
			};
			j = j + 1
		};
		print("Number of high scores (>=90): ");
		print(highScores)
	`

	fmt.Print("=== Simple Compiler - Full Featured Edition ===\n\n")
	fmt.Println("Executing program...")
	fmt.Println("\n=== Output ===")

	lex := lexer.New(input)
	p := parser.New(lex)
	ast := p.Parse()

	if len(p.Errors()) > 0 {
		fmt.Println("\n=== Parser Errors ===")
		for _, err := range p.Errors() {
			fmt.Println(err)
		}
		return
	}

	env := evaluator.NewEnvironment()
	eval := evaluator.New(env)
	result := eval.Eval(ast)

	fmt.Println("\n=== Execution Complete ===")
	if result != nil {
		fmt.Printf("Final result: %v\n", result)
	}

	// Display some final environment values
	fmt.Println("\n=== Sample Environment Values ===")
	printVar(env, "greeting")
	printVar(env, "result")
	printVar(env, "sum")
	printVar(env, "highScores")
}

func printVar(env *evaluator.Environment, name string) {
	val, ok := env.Get(name)
	if ok {
		fmt.Printf("%s = %v\n", name, val)
	}
}