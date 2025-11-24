package token

const (
	ILLEGAL = "ILLEGAL"
	EOF     = "EOF"

	// Literals
	INT    = "INT"
	STRING = "STRING"
	TRUE   = "TRUE"
	FALSE  = "FALSE"
	IDENT  = "IDENT"

	// Operators
	ASSIGN   = "="
	PLUS     = "+"
	MINUS    = "-"
	ASTERISK = "*"
	SLASH    = "/"
	BANG     = "!"

	// Comparison operators
	LT     = "<"
	GT     = ">"
	EQ     = "=="
	NOT_EQ = "!="
	LTE    = "<="
	GTE    = ">="

	// Logical operators
	AND = "&&"
	OR  = "||"

	// Delimiters
	SEMICOLON = ";"
	COMMA     = ","
	COLON     = ":"
	LPAREN    = "("
	RPAREN    = ")"
	LBRACE    = "{"
	RBRACE    = "}"
	LBRACKET  = "["
	RBRACKET  = "]"

	// Keywords
	IF       = "IF"
	ELSE     = "ELSE"
	WHILE    = "WHILE"
	PRINT    = "PRINT"
	FUNCTION = "FUNCTION"
	RETURN   = "RETURN"
)

var keywords = map[string]string{
	"true":     TRUE,
	"false":    FALSE,
	"if":       IF,
	"else":     ELSE,
	"while":    WHILE,
	"print":    PRINT,
	"function": FUNCTION,
	"return":   RETURN,
}

func LookupIdent(ident string) string {
	if tok, ok := keywords[ident]; ok {
		return tok
	}
	return IDENT
}

type Token struct {
	Type    string
	Literal string
	Line    int
	Column  int
}

type Position struct {
	Line   int
	Column int
}
