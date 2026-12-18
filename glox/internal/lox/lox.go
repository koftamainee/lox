package lox

import (
	"fmt"
	"os"

	"github.com/koftamainee/lox/glox/internal/interpreter"
	"github.com/koftamainee/lox/glox/internal/lexer"
	"github.com/koftamainee/lox/glox/internal/parser"
	"github.com/koftamainee/lox/glox/internal/resolver"
	"github.com/koftamainee/lox/glox/internal/token"
)

type LoxErrorReporter struct {
	HadError        bool
	HadRuntimeError bool
}

type Lox struct {
	ErrorReporter *LoxErrorReporter

	interpreter interpreter.Interpreter
}

func New() Lox {
	err := LoxErrorReporter{
		HadError:        false,
		HadRuntimeError: false,
	}
	interpreter := interpreter.New(&err)
	return Lox{
		ErrorReporter: &err,
		interpreter:   interpreter,
	}

}

func (l *Lox) Run(bytes string) {
	lex := lexer.New(bytes, l.ErrorReporter)
	l.runTokens(lex.ScanTokens())
}

func (l *Lox) runTokens(tokens []token.Token) {
	parse := parser.New(tokens, l.ErrorReporter)
	statements := parse.Parse()

	if l.ErrorReporter.HadError {
		return
	}

	resolver := resolver.New(l.interpreter, l.ErrorReporter)
	resolver.Resolve(statements)

	if l.ErrorReporter.HadError {
		return
	}

	l.interpreter.Interpret(statements)
}

func (l *Lox) RunPromptInput(source string) bool {
	lex := lexer.New(source, l.ErrorReporter)
	tokens, complete := lex.ScanPromptTokens()
	if l.ErrorReporter.HadError {
		return true
	}
	if !complete {
		return false
	}
	if len(tokens) == 1 {
		return true
	}

	var closing []token.Type
	for _, t := range tokens {
		switch t.TokenType {
		case token.LeftBrace:
			closing = append(closing, token.RightBrace)
		case token.LeftParen:
			closing = append(closing, token.RightParen)
		case token.RightParen, token.RightBrace:
			if len(closing) == 0 || closing[len(closing)-1] != t.TokenType {
				l.ErrorReporter.ErrorAt(t, "Unexpected closing delimiter.")
				return true
			}
			closing = closing[:len(closing)-1]
		}
	}
	if len(closing) > 0 {
		return false
	}

	statement := tokens[len(tokens)-2].TokenType == token.Semicolon
	switch tokens[0].TokenType {
	case token.Class, token.Var, token.LeftBrace, token.If, token.While,
		token.For, token.Print, token.Break, token.Return:
		statement = true
	case token.Fun:
		statement = statement || tokens[1].TokenType == token.Identifier
	}
	if statement {
		l.runTokens(tokens)
	} else {
		l.evaluateTokens(tokens)
	}
	return true
}

func (l *Lox) evaluateTokens(tokens []token.Token) {
	parse := parser.New(tokens, l.ErrorReporter)
	expr := parse.ParseExpression()

	if l.ErrorReporter.HadError {
		return
	}

	res := resolver.New(l.interpreter, l.ErrorReporter)
	res.ResolveExpression(expr)
	if l.ErrorReporter.HadError {
		return
	}

	value := l.interpreter.Evaluate(expr)

	if l.ErrorReporter.HadRuntimeError {
		return
	}

	fmt.Println(value)

}

func (r *LoxErrorReporter) Error(line int, message string) {
	r.report(line, "", message)
}

func (r *LoxErrorReporter) ErrorAt(t token.Token, message string) {
	if t.TokenType == token.EOF {
		r.report(t.Line, "at end", message)
	} else {
		r.report(t.Line, fmt.Sprintf("at '%s'", t.Lexeme), message)
	}
}

func (r *LoxErrorReporter) InternalError(message string) {
	fmt.Fprintf(os.Stderr, "Glox internal error: %s\n", message)

	r.HadError = true
}

func (r *LoxErrorReporter) RuntimeError(t token.Token, message string) {
	fmt.Fprintf(os.Stderr, "[line %d] Runtime error: %s\n", t.Line, message)
	r.HadRuntimeError = true
}

func (r *LoxErrorReporter) report(line int, where string, message string) {
	fmt.Fprintf(os.Stderr, "[line %d] Error %s: %s\n", line, where, message)

	r.HadError = true
}
