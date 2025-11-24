package main

import (
	"fmt"

	"github.com/phillips/simple-compiler/internal/evaluator"
	"github.com/phillips/simple-compiler/internal/lexer"
	"github.com/phillips/simple-compiler/internal/parser"
)

func main() {
	// Test each feature separately
	tests := []struct {
		name  string
		input string
	}{
		{
			name: "Strings",
			input: `
				greeting = "Hello, " + "World!";
				print(greeting);
			`,
		},
		{
			name: "Functions",
			input: `
				function add(x, y) {
					return x + y
				}
				result = add(10, 20);
				print(result);
			`,
		},
		{
			name: "Arrays",
			input: `
				numbers = [1, 2, 3, 4, 5];
				print(numbers);
				print(numbers[0]);
			`,
		},
		{
			name: "Hash Maps",
			input: `
				person = {
					"name": "Alice",
					"age": 30
				};
				print(person["name"]);
			`,
		},
		{
			name: "Factorial",
			input: `
				function factorial(n) {
					if (n <= 1) {
						return 1
					} else {
						return n * factorial(n - 1)
					}
				}
				print(factorial(5));
			`,
		},
	}

	for _, test := range tests {
		fmt.Printf("\n=== Testing: %s ===\n", test.name)

		lex := lexer.New(test.input)
		p := parser.New(lex)
		ast := p.Parse()

		if len(p.Errors()) > 0 {
			fmt.Println("Parser Errors:")
			for _, err := range p.Errors() {
				fmt.Println(err)
			}
			continue
		}

		env := evaluator.NewEnvironment()
		eval := evaluator.New(env)
		result := eval.Eval(ast)

		fmt.Printf("Result: %v\n", result)
	}
}