package interpreter

import (
	"fmt"

	"github.com/koftamainee/lox/glox/internal/ast"
	"github.com/koftamainee/lox/glox/internal/environment"
	"github.com/koftamainee/lox/glox/internal/token"
)

// type LoxCallable interface {
// 	Call(interpreter *Interpreter, args []any) any
// 	Arity() int
// 	String() string
// }

type loxFunction struct {
	owner         *loxClass
	closure       *environment.Environment
	Name          *token.Token
	Function      *ast.FunExpression
	isInitializer bool
}

func (f *loxFunction) Call(interpreter *Interpreter, args []any) (any, error) {
	previous := interpreter.currentClass
	interpreter.currentClass = f.owner
	defer func() { interpreter.currentClass = previous }()
	env := environment.New(f.closure)

	for i, param := range f.Function.Params {
		env.Define(param.Lexeme, args[i])
	}

	block := ast.BlockStatement{Statements: f.Function.Body}

	err := interpreter.execBlockStmt(&block, env)
	if err != nil {
		ret, ok := err.(returnErr)
		if ok {
			return ret.Value, nil // returns something, no errors
		}
		return nil, err // returns nothing, error
	}

	if f.isInitializer {
		return f.closure.GetAt(0, "this")
	}

	return nil, nil // returns nothing, no errors
}

func (f *loxFunction) Bind(object loxObject) *loxFunction {
	env := environment.New(f.closure)
	env.Define("this", object)
	bound := *f
	bound.closure = env
	return &bound
}

func (f *loxFunction) Arity() int {
	return len(f.Function.Params)
}

func (f *loxFunction) String() string {
	if f.Name != nil {
		return fmt.Sprintf("<fn %s>", f.Name.Lexeme)
	}
	return "<fn lambda>"
}
