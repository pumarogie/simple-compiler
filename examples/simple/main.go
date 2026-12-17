package main

import (
	"fmt"

	"github.com/phillips/simple-compiler/internal/evaluator"
	"github.com/phillips/simple-compiler/internal/lexer"
	"github.com/phillips/simple-compiler/internal/parser"
)

func main() {
	// Simple test
	input := `
		x = 10;
		y = 20;
		print(x + y);

		greeting = "Hello, " + "World!";
		print(greeting);

		function add(a, b) { return a + b }
		print(add(5, 3));

		numbers = [1, 2, 3];
		print(numbers);
		print(length(numbers));
	`

	fmt.Println("=== Simple Test ===")

	lex := lexer.New(input)
	p := parser.New(lex)
	ast := p.Parse()

	if len(p.Errors()) > 0 {
		fmt.Println("Parser Errors:")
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
}