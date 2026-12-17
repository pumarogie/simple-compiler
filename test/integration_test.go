package test

import (
	"testing"

	"github.com/phillips/simple-compiler/internal/ast"
	"github.com/phillips/simple-compiler/internal/evaluator"
	"github.com/phillips/simple-compiler/internal/lexer"
	"github.com/phillips/simple-compiler/internal/parser"
	"github.com/phillips/simple-compiler/internal/token"
)

func TestLexer(t *testing.T) {
	input := "x = 3 + 5 * (2 - 1)"
	tests := []struct {
		expectedType    string
		expectedLiteral string
	}{
		{token.IDENT, "x"},
		{token.ASSIGN, "="},
		{token.INT, "3"},
		{token.PLUS, "+"},
		{token.INT, "5"},
		{token.ASTERISK, "*"},
		{token.LPAREN, "("},
		{token.INT, "2"},
		{token.MINUS, "-"},
		{token.INT, "1"},
		{token.RPAREN, ")"},
		{token.EOF, ""},
	}

	l := lexer.New(input)

	for i, tt := range tests {
		tok := l.NextToken()

		if tok.Type != tt.expectedType {
			t.Fatalf("tests[%d] - tokentype wrong. expected=%q, got=%q", i, tt.expectedType, tok.Type)
		}

		if tok.Literal != tt.expectedLiteral {
			t.Fatalf("tests[%d] - literal wrong. expected=%q, got=%q", i, tt.expectedLiteral, tok.Literal)
		}
	}
}

func TestLexerEdgeCases(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  []struct {
			tokenType string
			literal   string
		}
	}{
		{
			name:  "empty input",
			input: "",
			want: []struct {
				tokenType string
				literal   string
			}{
				{token.EOF, ""},
			},
		},
		{
			name:  "whitespace only",
			input: "   \t\n  ",
			want: []struct {
				tokenType string
				literal   string
			}{
				{token.EOF, ""},
			},
		},
		{
			name:  "multiple digit numbers",
			input: "123 + 456",
			want: []struct {
				tokenType string
				literal   string
			}{
				{token.INT, "123"},
				{token.PLUS, "+"},
				{token.INT, "456"},
				{token.EOF, ""},
			},
		},
		{
			name:  "multi-character identifiers",
			input: "myVar = anotherVar",
			want: []struct {
				tokenType string
				literal   string
			}{
				{token.IDENT, "myVar"},
				{token.ASSIGN, "="},
				{token.IDENT, "anotherVar"},
				{token.EOF, ""},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			l := lexer.New(tt.input)
			for i, expected := range tt.want {
				tok := l.NextToken()
				if tok.Type != expected.tokenType {
					t.Errorf("token[%d] - wrong type. expected=%q, got=%q", i, expected.tokenType, tok.Type)
				}
				if tok.Literal != expected.literal {
					t.Errorf("token[%d] - wrong literal. expected=%q, got=%q", i, expected.literal, tok.Literal)
				}
			}
		})
	}
}

func singleStatement(t *testing.T, node ast.Node) ast.Node {
	t.Helper()
	program, ok := node.(*ast.Program)
	if !ok {
		t.Fatalf("expected *ast.Program, got %T", node)
	}
	if len(program.Statements) != 1 {
		t.Fatalf("expected one statement, got %d", len(program.Statements))
	}
	return program.Statements[0]
}

func singleExpression(t *testing.T, node ast.Node) ast.Node {
	t.Helper()
	statement := singleStatement(t, node)
	expr, ok := statement.(*ast.ExpressionStatement)
	if !ok {
		t.Fatalf("expected *ast.ExpressionStatement, got %T", statement)
	}
	return expr.Expression
}

func TestParserIntegerLiteral(t *testing.T) {
	input := "5"
	lex := lexer.New(input)
	p := parser.New(lex)
	node := singleExpression(t, p.Parse())

	intLit, ok := node.(*ast.IntegerLiteral)
	if !ok {
		t.Fatalf("node is not *ast.IntegerLiteral. got=%T", node)
	}

	if intLit.Value != 5 {
		t.Errorf("intLit.Value wrong. expected=5, got=%d", intLit.Value)
	}
}

func TestParserIdentifier(t *testing.T) {
	input := "myVar"
	lex := lexer.New(input)
	p := parser.New(lex)
	node := singleExpression(t, p.Parse())

	ident, ok := node.(*ast.Identifier)
	if !ok {
		t.Fatalf("node is not *ast.Identifier. got=%T", node)
	}

	if ident.Name != "myVar" {
		t.Errorf("ident.Name wrong. expected='myVar', got=%s", ident.Name)
	}
}

func TestParserInfixExpressions(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		operator string
		left     int64
		right    int64
	}{
		{"addition", "5 + 3", "+", 5, 3},
		{"subtraction", "10 - 4", "-", 10, 4},
		{"multiplication", "6 * 7", "*", 6, 7},
		{"division", "20 / 5", "/", 20, 5},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			lex := lexer.New(tt.input)
			p := parser.New(lex)
			node := singleExpression(t, p.Parse())

			infixExp, ok := node.(*ast.InfixExpression)
			if !ok {
				t.Fatalf("node is not *ast.InfixExpression. got=%T", node)
			}

			if infixExp.Operator != tt.operator {
				t.Errorf("operator wrong. expected=%s, got=%s", tt.operator, infixExp.Operator)
			}

			leftLit, ok := infixExp.Left.(*ast.IntegerLiteral)
			if !ok {
				t.Fatalf("left is not *ast.IntegerLiteral. got=%T", infixExp.Left)
			}
			if leftLit.Value != tt.left {
				t.Errorf("left value wrong. expected=%d, got=%d", tt.left, leftLit.Value)
			}

			rightLit, ok := infixExp.Right.(*ast.IntegerLiteral)
			if !ok {
				t.Fatalf("right is not *ast.IntegerLiteral. got=%T", infixExp.Right)
			}
			if rightLit.Value != tt.right {
				t.Errorf("right value wrong. expected=%d, got=%d", tt.right, rightLit.Value)
			}
		})
	}
}

func TestParserOperatorPrecedence(t *testing.T) {
	tests := []struct {
		name  string
		input string
		check func(*testing.T, ast.Node)
	}{
		{
			name:  "multiplication before addition",
			input: "2 + 3 * 4",
			check: func(t *testing.T, node ast.Node) {
				infixExp, ok := node.(*ast.InfixExpression)
				if !ok {
					t.Fatalf("node is not *ast.InfixExpression. got=%T", node)
				}
				if infixExp.Operator != "+" {
					t.Errorf("root operator wrong. expected='+', got=%s", infixExp.Operator)
				}

				rightInfix, ok := infixExp.Right.(*ast.InfixExpression)
				if !ok {
					t.Fatalf("right is not *ast.InfixExpression. got=%T", infixExp.Right)
				}
				if rightInfix.Operator != "*" {
					t.Errorf("right operator wrong. expected='*', got=%s", rightInfix.Operator)
				}
			},
		},
		{
			name:  "division before subtraction",
			input: "10 - 6 / 2",
			check: func(t *testing.T, node ast.Node) {
				// Should parse as: 10 - (6 / 2)
				infixExp, ok := node.(*ast.InfixExpression)
				if !ok {
					t.Fatalf("node is not *ast.InfixExpression. got=%T", node)
				}
				if infixExp.Operator != "-" {
					t.Errorf("root operator wrong. expected='-', got=%s", infixExp.Operator)
				}

				rightInfix, ok := infixExp.Right.(*ast.InfixExpression)
				if !ok {
					t.Fatalf("right is not *ast.InfixExpression. got=%T", infixExp.Right)
				}
				if rightInfix.Operator != "/" {
					t.Errorf("right operator wrong. expected='/', got=%s", rightInfix.Operator)
				}
			},
		},
		{
			name:  "left associativity for same precedence",
			input: "10 - 5 - 2",
			check: func(t *testing.T, node ast.Node) {
				// Should parse as: (10 - 5) - 2
				infixExp, ok := node.(*ast.InfixExpression)
				if !ok {
					t.Fatalf("node is not *ast.InfixExpression. got=%T", node)
				}
				if infixExp.Operator != "-" {
					t.Errorf("root operator wrong. expected='-', got=%s", infixExp.Operator)
				}

				leftInfix, ok := infixExp.Left.(*ast.InfixExpression)
				if !ok {
					t.Fatalf("left is not *ast.InfixExpression. got=%T", infixExp.Left)
				}
				if leftInfix.Operator != "-" {
					t.Errorf("left operator wrong. expected='-', got=%s", leftInfix.Operator)
				}
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			lex := lexer.New(tt.input)
			p := parser.New(lex)
			node := singleExpression(t, p.Parse())
			tt.check(t, node)
		})
	}
}

func TestParserParentheses(t *testing.T) {
	input := "(5 + 3) * 2"
	lex := lexer.New(input)
	p := parser.New(lex)
	node := singleExpression(t, p.Parse())

	// Should parse as: (5 + 3) * 2
	infixExp, ok := node.(*ast.InfixExpression)
	if !ok {
		t.Fatalf("node is not *ast.InfixExpression. got=%T", node)
	}

	if infixExp.Operator != "*" {
		t.Errorf("operator wrong. expected='*', got=%s", infixExp.Operator)
	}

	leftInfix, ok := infixExp.Left.(*ast.InfixExpression)
	if !ok {
		t.Fatalf("left is not *ast.InfixExpression. got=%T", infixExp.Left)
	}

	if leftInfix.Operator != "+" {
		t.Errorf("left operator wrong. expected='+', got=%s", leftInfix.Operator)
	}
}

func TestParserAssignment(t *testing.T) {
	input := "x = 10 + 5"
	lex := lexer.New(input)
	p := parser.New(lex)
	node := singleStatement(t, p.Parse())

	assignment, ok := node.(*ast.Assignment)
	if !ok {
		t.Fatalf("node is not *ast.Assignment. got=%T", node)
	}

	if assignment.Name.Name != "x" {
		t.Errorf("assignment name wrong. expected='x', got=%s", assignment.Name.Name)
	}

	infixExp, ok := assignment.Value.(*ast.InfixExpression)
	if !ok {
		t.Fatalf("assignment value is not *ast.InfixExpression. got=%T", assignment.Value)
	}

	if infixExp.Operator != "+" {
		t.Errorf("operator wrong. expected='+', got=%s", infixExp.Operator)
	}
}

func TestParserErrors(t *testing.T) {
	tests := []struct {
		name          string
		input         string
		expectError   bool
		errorContains string
	}{
		{
			name:          "unclosed parenthesis",
			input:         "(5 + 3",
			expectError:   true,
			errorContains: "expected ')' after expression",
		},
		{
			name:        "valid expression",
			input:       "5 + 3",
			expectError: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			lex := lexer.New(tt.input)
			p := parser.New(lex)
			p.Parse()

			hasError := len(p.Errors()) > 0
			if hasError != tt.expectError {
				t.Errorf("error expectation wrong. expected error=%v, got=%v (errors: %v)",
					tt.expectError, hasError, p.Errors())
			}

			if tt.expectError && len(p.Errors()) > 0 {
				found := false
				for _, err := range p.Errors() {
					if len(tt.errorContains) == 0 || containsString(err, tt.errorContains) {
						found = true
						break
					}
				}
				if !found && len(tt.errorContains) > 0 {
					t.Errorf("expected error containing %q, got errors: %v", tt.errorContains, p.Errors())
				}
			}
		})
	}
}

func TestEvaluatorIntegerLiteral(t *testing.T) {
	input := "42"
	lex := lexer.New(input)
	p := parser.New(lex)
	node := p.Parse()

	env := evaluator.NewEnvironment()
	eval := evaluator.New(env)
	result := eval.Eval(node)

	if result != int64(42) {
		t.Errorf("result wrong. expected=42, got=%d", result)
	}
}

func TestEvaluatorArithmetic(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected int64
	}{
		{"addition", "5 + 3", 8},
		{"subtraction", "10 - 4", 6},
		{"multiplication", "6 * 7", 42},
		{"division", "20 / 5", 4},
		{"complex expression", "2 + 3 * 4", 14},
		{"with parentheses", "(2 + 3) * 4", 20},
		{"nested operations", "10 + 2 * (5 - 3)", 14},
		{"multiple operations", "100 / 10 + 5 * 2", 20},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			lex := lexer.New(tt.input)
			p := parser.New(lex)
			node := p.Parse()

			env := evaluator.NewEnvironment()
			eval := evaluator.New(env)
			result := eval.Eval(node)

			if result != tt.expected {
				t.Errorf("result wrong. expected=%d, got=%d", tt.expected, result)
			}
		})
	}
}

func TestEvaluatorAssignment(t *testing.T) {
	input := "x = 10"
	lex := lexer.New(input)
	p := parser.New(lex)
	node := p.Parse()

	env := evaluator.NewEnvironment()
	eval := evaluator.New(env)
	result := eval.Eval(node)

	if result != int64(10) {
		t.Errorf("result wrong. expected=10, got=%d", result)
	}

	val, ok := env.Get("x")
	if !ok {
		t.Fatal("variable 'x' not found in environment")
	}

	if val != int64(10) {
		t.Errorf("stored value wrong. expected=10, got=%d", val)
	}
}

func TestEvaluatorVariableReference(t *testing.T) {
	env := evaluator.NewEnvironment()
	env.Set("x", int64(42))

	input := "x + 8"
	lex := lexer.New(input)
	p := parser.New(lex)
	node := p.Parse()

	eval := evaluator.New(env)
	result := eval.Eval(node)

	if result != int64(50) {
		t.Errorf("result wrong. expected=50, got=%d", result)
	}
}

func TestEvaluatorAssignmentWithExpression(t *testing.T) {
	input := "y = 3 + 5 * 2"
	lex := lexer.New(input)
	p := parser.New(lex)
	node := p.Parse()

	env := evaluator.NewEnvironment()
	eval := evaluator.New(env)
	result := eval.Eval(node)

	if result != int64(13) {
		t.Errorf("result wrong. expected=13, got=%d", result)
	}

	val, ok := env.Get("y")
	if !ok {
		t.Fatal("variable 'y' not found in environment")
	}

	if val != int64(13) {
		t.Errorf("stored value wrong. expected=13, got=%d", val)
	}
}

func TestIntegrationFullPipeline(t *testing.T) {
	tests := []struct {
		name        string
		input       string
		expected    int64
		checkEnv    bool
		varName     string
		expectedVar int64
	}{
		{
			name:        "simple assignment",
			input:       "x = 5",
			expected:    5,
			checkEnv:    true,
			varName:     "x",
			expectedVar: 5,
		},
		{
			name:        "assignment with complex expression",
			input:       "result = 3 + 5 * (10 - 8)",
			expected:    13,
			checkEnv:    true,
			varName:     "result",
			expectedVar: 13,
		},
		{
			name:     "expression only",
			input:    "7 * 6",
			expected: 42,
			checkEnv: false,
		},
		{
			name:     "nested parentheses",
			input:    "((10 + 5) * 2) / 3",
			expected: 10,
			checkEnv: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			lex := lexer.New(tt.input)
			p := parser.New(lex)
			ast := p.Parse()

			if len(p.Errors()) > 0 {
				t.Fatalf("parser errors: %v", p.Errors())
			}

			env := evaluator.NewEnvironment()
			eval := evaluator.New(env)
			result := eval.Eval(ast)

			if result != tt.expected {
				t.Errorf("result wrong. expected=%d, got=%d", tt.expected, result)
			}

			if tt.checkEnv {
				val, ok := env.Get(tt.varName)
				if !ok {
					t.Fatalf("variable '%s' not found in environment", tt.varName)
				}
				if val != tt.expectedVar {
					t.Errorf("environment variable wrong. expected=%d, got=%d", tt.expectedVar, val)
				}
			}
		})
	}
}

func TestIntegrationChainedOperations(t *testing.T) {
	env := evaluator.NewEnvironment()
	eval := evaluator.New(env)

	// First assignment
	input1 := "a = 10"
	lex1 := lexer.New(input1)
	p1 := parser.New(lex1)
	ast1 := p1.Parse()
	result1 := eval.Eval(ast1)

	if result1 != int64(10) {
		t.Errorf("first assignment result wrong. expected=10, got=%d", result1)
	}

	input2 := "b = a + 5"
	lex2 := lexer.New(input2)
	p2 := parser.New(lex2)
	ast2 := p2.Parse()
	result2 := eval.Eval(ast2)

	if result2 != int64(15) {
		t.Errorf("second assignment result wrong. expected=15, got=%d", result2)
	}

	input3 := "c = a * b"
	lex3 := lexer.New(input3)
	p3 := parser.New(lex3)
	ast3 := p3.Parse()
	result3 := eval.Eval(ast3)

	if result3 != int64(150) {
		t.Errorf("third assignment result wrong. expected=150, got=%d", result3)
	}

	// Verify all variables exist with correct values
	if val, ok := env.Get("a"); !ok || val != int64(10) {
		t.Errorf("variable 'a' wrong. expected=10, got=%d", val)
	}
	if val, ok := env.Get("b"); !ok || val != int64(15) {
		t.Errorf("variable 'b' wrong. expected=15, got=%d", val)
	}
	if val, ok := env.Get("c"); !ok || val != int64(150) {
		t.Errorf("variable 'c' wrong. expected=150, got=%d", val)
	}
}

// Helper function
func containsString(s, substr string) bool {
	return len(s) >= len(substr) && (s == substr || findSubstring(s, substr))
}

func findSubstring(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}

func TestStatementProgress(t *testing.T) {
	for _, tc := range []struct {
		input     string
		wantError bool
	}{
		{"if (true) { print(1); };", false},
		{"} print(2);", true},
		{"{ ) }", true},
	} {
		p := parser.New(lexer.New(tc.input))
		p.Parse()
		if (len(p.Errors()) > 0) != tc.wantError {
			t.Errorf("%q: errors = %v", tc.input, p.Errors())
		}
	}
}

func TestIdentifierWithDigits(t *testing.T) {
	l := lexer.New("str1 = 2")
	if tok := l.NextToken(); tok.Type != token.IDENT || tok.Literal != "str1" {
		t.Fatalf("unexpected identifier: %v", tok)
	}
}
