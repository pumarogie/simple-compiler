package main

import (
	"fmt"
	"time"

	"github.com/phillips/simple-compiler/internal/evaluator"
	"github.com/phillips/simple-compiler/internal/lexer"
	"github.com/phillips/simple-compiler/internal/parser"
)

func runTest(name, input string) {
	fmt.Printf("\n=== %s ===\n", name)

	start := time.Now()
	timeout := time.After(2 * time.Second)
	done := make(chan bool)

	go func() {
		lex := lexer.New(input)
		p := parser.New(lex)
		ast := p.Parse()

		if len(p.Errors()) > 0 {
			fmt.Println("Parser Errors:")
			for _, err := range p.Errors() {
				fmt.Println(err)
			}
			done <- true
			return
		}

		env := evaluator.NewEnvironment()
		eval := evaluator.New(env)
		result := eval.Eval(ast)

		if result != nil {
			fmt.Printf("Result: %v\n", result)
		}
		done <- true
	}()

	select {
	case <-done:
		fmt.Printf("Completed in %v\n", time.Since(start))
	case <-timeout:
		fmt.Println("TIMEOUT - Test hung!")
	}
}

func main() {
	tests := []struct {
		name  string
		input string
	}{
		{
			"1. Simple print",
			`print(42);`,
		},
		{
			"2. Variable assignment",
			`x = 10; print(x);`,
		},
		{
			"3. String literal",
			`s = "hello"; print(s);`,
		},
		{
			"4. String concatenation",
			`greeting = "Hello, " + "World!"; print(greeting);`,
		},
		{
			"5. Simple function",
			`function add(x, y) { return x + y } print(add(5, 3));`,
		},
		{
			"6. Closure",
			`function makeAdder(x) { return function(y) { return x + y } } addFive = makeAdder(5); print(addFive(10));`,
		},
		{
			"7. Array",
			`numbers = [1, 2, 3]; print(numbers);`,
		},
		{
			"8. Array indexing",
			`numbers = [1, 2, 3]; print(numbers[0]);`,
		},
		{
			"9. Hash map",
			`person = {"name": "Alice"}; print(person["name"]);`,
		},
		{
			"10. While loop",
			`i = 0; while (i < 3) { print(i); i = i + 1 };`,
		},
		{
			"11. If statement",
			`x = 10; if (x > 5) { print("greater") } else { print("less") };`,
		},
		{
			"12. Recursion",
			`function factorial(n) { if (n <= 1) { return 1 } else { return n * factorial(n - 1) } } print(factorial(5));`,
		},
	}

	for _, test := range tests {
		runTest(test.name, test.input)
	}
}