package evaluator

import (
	"fmt"
	"hash/fnv"

	"github.com/phillips/simple-compiler/internal/ast"
)

// Object types
type Function struct {
	Parameters []*ast.Identifier
	Body       *ast.BlockStatement
	Env        *Environment
}

type Array struct {
	Elements []interface{}
}

type HashMap struct {
	Pairs map[HashKey]HashPair
}

type HashKey struct {
	Type  string
	Value uint64
}

type HashPair struct {
	Key   interface{}
	Value interface{}
}

type Hashable interface {
	HashKey() HashKey
}

type ReturnValue struct {
	Value interface{}
}

// Evaluator
type Evaluator struct {
	env *Environment
}

func New(env *Environment) *Evaluator {
	return &Evaluator{env: env}
}

func (e *Evaluator) Eval(node ast.Node) interface{} {
	return e.eval(node, e.env)
}

func (e *Evaluator) eval(node ast.Node, env *Environment) interface{} {
	switch n := node.(type) {
	case *ast.Program:
		return e.evalProgram(n, env)
	case *ast.IntegerLiteral:
		return n.Value
	case *ast.StringLiteral:
		return n.Value
	case *ast.BooleanLiteral:
		return n.Value
	case *ast.ArrayLiteral:
		return e.evalArrayLiteral(n, env)
	case *ast.HashLiteral:
		return e.evalHashLiteral(n, env)
	case *ast.FunctionLiteral:
		return &Function{
			Parameters: n.Parameters,
			Body:       n.Body,
			Env:        env,
		}
	case *ast.Identifier:
		if val, ok := env.Get(n.Name); ok {
			return val
		}
		// Check for built-in functions
		if n.Name == "length" {
			return "builtin:length"
		}
		fmt.Printf("error: undefined variable: %s\n", n.Name)
		return nil
	case *ast.Assignment:
		val := e.eval(n.Value, env)
		env.Set(n.Name.Name, val)
		return val
	case *ast.ExpressionStatement:
		return e.eval(n.Expression, env)
	case *ast.InfixExpression:
		return e.evalInfixExpression(n, env)
	case *ast.PrefixExpression:
		return e.evalPrefixExpression(n, env)
	case *ast.CallExpression:
		return e.evalCallExpression(n, env)
	case *ast.IndexExpression:
		return e.evalIndexExpression(n, env)
	case *ast.BlockStatement:
		return e.evalBlockStatement(n, env)
	case *ast.IfStatement:
		return e.evalIfStatement(n, env)
	case *ast.WhileStatement:
		return e.evalWhileStatement(n, env)
	case *ast.PrintStatement:
		return e.evalPrintStatement(n, env)
	case *ast.ReturnStatement:
		val := e.eval(n.Value, env)
		return &ReturnValue{Value: val}
	}
	return nil
}

func (e *Evaluator) evalProgram(program *ast.Program, env *Environment) interface{} {
	var result interface{}
	for _, stmt := range program.Statements {
		result = e.eval(stmt, env)
		if returnValue, ok := result.(*ReturnValue); ok {
			return returnValue.Value
		}
	}
	return result
}

func (e *Evaluator) evalBlockStatement(block *ast.BlockStatement, env *Environment) interface{} {
	var result interface{}
	for _, stmt := range block.Statements {
		result = e.eval(stmt, env)
		if returnValue, ok := result.(*ReturnValue); ok {
			return returnValue
		}
	}
	return result
}

func (e *Evaluator) evalIfStatement(ifStmt *ast.IfStatement, env *Environment) interface{} {
	condition := e.eval(ifStmt.Condition, env)

	if isTruthy(condition) {
		return e.eval(ifStmt.Consequence, env)
	} else if ifStmt.Alternative != nil {
		return e.eval(ifStmt.Alternative, env)
	}

	return nil
}

func (e *Evaluator) evalWhileStatement(whileStmt *ast.WhileStatement, env *Environment) interface{} {
	var result interface{}

	for {
		condition := e.eval(whileStmt.Condition, env)
		if !isTruthy(condition) {
			break
		}
		result = e.eval(whileStmt.Body, env)
		if returnValue, ok := result.(*ReturnValue); ok {
			return returnValue
		}
	}

	return result
}

func (e *Evaluator) evalPrintStatement(printStmt *ast.PrintStatement, env *Environment) interface{} {
	val := e.eval(printStmt.Expression, env)
	fmt.Println(val)
	return val
}

func (e *Evaluator) evalPrefixExpression(prefix *ast.PrefixExpression, env *Environment) interface{} {
	right := e.eval(prefix.Right, env)

	switch prefix.Operator {
	case "!":
		return !isTruthy(right)
	case "-":
		if intVal, ok := right.(int64); ok {
			return -intVal
		}
		fmt.Println("error: minus operator only works with integers")
		return nil
	default:
		fmt.Printf("error: unknown operator: %s\n", prefix.Operator)
		return nil
	}
}

func (e *Evaluator) evalInfixExpression(infix *ast.InfixExpression, env *Environment) interface{} {
	left := e.eval(infix.Left, env)
	right := e.eval(infix.Right, env)

	// Handle string concatenation
	if infix.Operator == "+" {
		if leftStr, ok1 := left.(string); ok1 {
			if rightStr, ok2 := right.(string); ok2 {
				return leftStr + rightStr
			}
		}
	}

	// Arithmetic operators (require integers)
	switch infix.Operator {
	case "+", "-", "*", "/":
		leftInt, leftOk := left.(int64)
		rightInt, rightOk := right.(int64)
		if leftOk && rightOk {
			return e.evalIntegerInfixExpression(leftInt, infix.Operator, rightInt)
		}
		if infix.Operator != "+" { // + can be used for string concat
			fmt.Println("error: arithmetic operators require integer operands")
			return nil
		}
	}

	// Comparison operators
	switch infix.Operator {
	case "<", ">", "<=", ">=":
		// Try integers first
		if leftInt, ok1 := left.(int64); ok1 {
			if rightInt, ok2 := right.(int64); ok2 {
				return e.evalIntegerComparison(leftInt, infix.Operator, rightInt)
			}
		}
		// Try strings
		if leftStr, ok1 := left.(string); ok1 {
			if rightStr, ok2 := right.(string); ok2 {
				return e.evalStringComparison(leftStr, infix.Operator, rightStr)
			}
		}
		fmt.Println("error: comparison operators require matching types")
		return nil
	case "==":
		return left == right
	case "!=":
		return left != right
	}

	// Logical operators
	switch infix.Operator {
	case "&&":
		return isTruthy(left) && isTruthy(right)
	case "||":
		return isTruthy(left) || isTruthy(right)
	}

	fmt.Printf("error: unknown operator: %s\n", infix.Operator)
	return nil
}

func (e *Evaluator) evalIntegerInfixExpression(left int64, operator string, right int64) interface{} {
	switch operator {
	case "+":
		return left + right
	case "-":
		return left - right
	case "*":
		return left * right
	case "/":
		if right == 0 {
			fmt.Println("error: division by zero")
			return int64(0)
		}
		return left / right
	default:
		return nil
	}
}

func (e *Evaluator) evalIntegerComparison(left int64, operator string, right int64) bool {
	switch operator {
	case "<":
		return left < right
	case ">":
		return left > right
	case "<=":
		return left <= right
	case ">=":
		return left >= right
	default:
		return false
	}
}

func (e *Evaluator) evalStringComparison(left string, operator string, right string) bool {
	switch operator {
	case "<":
		return left < right
	case ">":
		return left > right
	case "<=":
		return left <= right
	case ">=":
		return left >= right
	default:
		return false
	}
}

func (e *Evaluator) evalArrayLiteral(array *ast.ArrayLiteral, env *Environment) interface{} {
	elements := []interface{}{}
	for _, elem := range array.Elements {
		val := e.eval(elem, env)
		elements = append(elements, val)
	}
	return &Array{Elements: elements}
}

func (e *Evaluator) evalHashLiteral(hash *ast.HashLiteral, env *Environment) interface{} {
	pairs := make(map[HashKey]HashPair)

	for keyNode, valueNode := range hash.Pairs {
		key := e.eval(keyNode, env)
		value := e.eval(valueNode, env)

		hashKey, ok := hashKey(key)
		if !ok {
			fmt.Printf("error: unusable as hash key: %T\n", key)
			return nil
		}

		pairs[hashKey] = HashPair{Key: key, Value: value}
	}

	return &HashMap{Pairs: pairs}
}

func (e *Evaluator) evalCallExpression(call *ast.CallExpression, env *Environment) interface{} {
	function := e.eval(call.Function, env)

	// Handle built-in functions
	if builtin, ok := function.(string); ok && builtin == "builtin:length" {
		if len(call.Arguments) != 1 {
			fmt.Println("error: wrong number of arguments for length()")
			return nil
		}
		arg := e.eval(call.Arguments[0], env)
		return e.evalLengthBuiltin(arg)
	}

	args := []interface{}{}
	for _, arg := range call.Arguments {
		val := e.eval(arg, env)
		args = append(args, val)
	}

	fn, ok := function.(*Function)
	if !ok {
		fmt.Printf("error: not a function: %T\n", function)
		return nil
	}

	if len(fn.Parameters) != len(args) {
		fmt.Printf("error: wrong number of arguments: expected %d, got %d\n",
			len(fn.Parameters), len(args))
		return nil
	}

	// Create new environment for function execution
	extendedEnv := NewEnclosedEnvironment(fn.Env)
	for i, param := range fn.Parameters {
		extendedEnv.Set(param.Name, args[i])
	}

	result := e.eval(fn.Body, extendedEnv)
	if returnValue, ok := result.(*ReturnValue); ok {
		return returnValue.Value
	}

	return result
}

func (e *Evaluator) evalIndexExpression(index *ast.IndexExpression, env *Environment) interface{} {
	left := e.eval(index.Left, env)
	idx := e.eval(index.Index, env)

	switch {
	case left == nil:
		return nil
	case isArray(left):
		return e.evalArrayIndexExpression(left, idx)
	case isHashMap(left):
		return e.evalHashIndexExpression(left, idx)
	default:
		fmt.Printf("error: index operator not supported: %T\n", left)
		return nil
	}
}

func (e *Evaluator) evalArrayIndexExpression(array interface{}, index interface{}) interface{} {
	arr := array.(*Array)
	idx, ok := index.(int64)
	if !ok {
		fmt.Println("error: array index must be an integer")
		return nil
	}

	if idx < 0 || idx >= int64(len(arr.Elements)) {
		fmt.Printf("error: array index out of bounds: %d\n", idx)
		return nil
	}

	return arr.Elements[idx]
}

func (e *Evaluator) evalHashIndexExpression(hashMap interface{}, index interface{}) interface{} {
	hm := hashMap.(*HashMap)

	key, ok := hashKey(index)
	if !ok {
		fmt.Printf("error: unusable as hash key: %T\n", index)
		return nil
	}

	pair, ok := hm.Pairs[key]
	if !ok {
		return nil
	}

	return pair.Value
}

func (e *Evaluator) evalLengthBuiltin(arg interface{}) interface{} {
	switch obj := arg.(type) {
	case string:
		return int64(len(obj))
	case *Array:
		return int64(len(obj.Elements))
	case *HashMap:
		return int64(len(obj.Pairs))
	default:
		fmt.Printf("error: argument to 'length' not supported: %T\n", arg)
		return nil
	}
}

// Helper functions
func isTruthy(val interface{}) bool {
	if val == nil {
		return false
	}
	if boolVal, ok := val.(bool); ok {
		return boolVal
	}
	if intVal, ok := val.(int64); ok {
		return intVal != 0
	}
	if strVal, ok := val.(string); ok {
		return strVal != ""
	}
	return true
}

func isArray(val interface{}) bool {
	_, ok := val.(*Array)
	return ok
}

func isHashMap(val interface{}) bool {
	_, ok := val.(*HashMap)
	return ok
}

func hashKey(key interface{}) (HashKey, bool) {
	switch k := key.(type) {
	case int64:
		return HashKey{Type: "INTEGER", Value: uint64(k)}, true
	case bool:
		var value uint64
		if k {
			value = 1
		} else {
			value = 0
		}
		return HashKey{Type: "BOOLEAN", Value: value}, true
	case string:
		h := fnv.New64a()
		h.Write([]byte(k))
		return HashKey{Type: "STRING", Value: h.Sum64()}, true
	default:
		return HashKey{}, false
	}
}