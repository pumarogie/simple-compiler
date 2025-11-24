package ast

type Node interface{}

// Program represents a list of statements
type Program struct {
	Statements []Node
}

// Literals
type IntegerLiteral struct {
	Value int64
}

type StringLiteral struct {
	Value string
}

type BooleanLiteral struct {
	Value bool
}

type Identifier struct {
	Name string
}

type ArrayLiteral struct {
	Elements []Node
}

type HashLiteral struct {
	Pairs map[Node]Node
}

type FunctionLiteral struct {
	Parameters []*Identifier
	Body       *BlockStatement
	Name       *Identifier // Optional, for named functions
}

// Expressions
type InfixExpression struct {
	Left     Node
	Operator string
	Right    Node
}

type PrefixExpression struct {
	Operator string
	Right    Node
}

type CallExpression struct {
	Function  Node   // Identifier or FunctionLiteral
	Arguments []Node
}

type IndexExpression struct {
	Left  Node // Array or HashMap
	Index Node
}

// Statements
type Assignment struct {
	Name  *Identifier
	Value Node
}

type ExpressionStatement struct {
	Expression Node
}

type BlockStatement struct {
	Statements []Node
}

type IfStatement struct {
	Condition   Node
	Consequence *BlockStatement
	Alternative *BlockStatement
}

type WhileStatement struct {
	Condition Node
	Body      *BlockStatement
}

type PrintStatement struct {
	Expression Node
}

type ReturnStatement struct {
	Value Node
}
