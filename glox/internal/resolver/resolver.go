package resolver

import (
	"github.com/koftamainee/lox/glox/internal/ast"
	"github.com/koftamainee/lox/glox/internal/data"
	errrp "github.com/koftamainee/lox/glox/internal/error"
	"github.com/koftamainee/lox/glox/internal/interpreter"
	"github.com/koftamainee/lox/glox/internal/token"
)

type functionKind int
type classKind int

const (
	notFunction functionKind = iota
	function
	method
	initializer
)

const (
	notClass = iota
	class
	subclass
)

type Resolver struct {
	interpreter     interpreter.Interpreter
	scopes          data.Stack[map[string]bool]
	errors          errrp.ErrorReporter
	currentFunction functionKind
	currentClass    classKind
}

func New(interpreter interpreter.Interpreter, errors errrp.ErrorReporter) Resolver {
	return Resolver{
		interpreter:     interpreter,
		errors:          errors,
		currentFunction: notFunction,
		currentClass:    notClass,
	}
}

func (r *Resolver) Resolve(statements []ast.Statement) {
	for _, statement := range statements {
		r.resolveStatement(statement)
	}
}

func (r *Resolver) resolveStatement(st ast.Statement) {
	switch s := st.(type) {
	case *ast.ExpressionStatement:
		r.resolveExpressionStmt(s)
	case *ast.PrintStatement:
		r.resolvePrintStmt(s)
	case *ast.VarStatement:
		r.resolveVarStmt(s)
	case *ast.BlockStatement:
		r.resolveBlockStmt(s)
	case *ast.IfStatement:
		r.resolveIfStmt(s)
	case *ast.WhileStatement:
		r.resolveWhileStmt(s)
	case *ast.FunStatement:
		r.resolveFunStmt(s)
	case *ast.ReturnStatement:
		r.resolveReturnStmt(s)
	case *ast.ClassStatement:
		r.resolveClassStmt(s)

	// no-op
	case *ast.BreakStatement:

	default:
		r.errors.InternalError("invalid statement type")
	}
}

func (r *Resolver) ResolveExpression(expr ast.Expression) {
	switch e := expr.(type) {
	case *ast.GroupingExpression:
		r.resolveGroupingExpr(e)
	case *ast.BinaryExpression:
		r.resolveBinaryExpr(e)
	case *ast.UnaryExpression:
		r.resolveUnaryExpr(e)
	case *ast.ConditionalExpression:
		r.resolveConditionalExpr(e)
	case *ast.VariableExpression:
		r.resolveVariableExpr(e)
	case *ast.AssignmentExpression:
		r.resolveAssignmentExpr(e)
	case *ast.LogicalExpression:
		r.resolveLogicalExpr(e)
	case *ast.CallExpression:
		r.resolveCallExpr(e)
	case *ast.FunExpression:
		r.resolveFunction(e, function)
	case *ast.GetExpression:
		r.resolveGetExpr(e)
	case *ast.SetExpression:
		r.resolveSetExpr(e)
	case *ast.SuperExpression:
		switch r.currentClass {
		case notClass:
			r.errors.ErrorAt(e.Keyword, "Can't use 'super' outside of a class.")
		case class:
			r.errors.ErrorAt(e.Keyword, "Can't use 'super' in a class with no superclass.")
		case subclass:
			r.resolveLocal(e, e.Keyword)
		}
	case *ast.ThisExpression:
		r.resolveThisExpr(e)

	// no-op
	case *ast.LiteralExpression:

	default:
		r.errors.InternalError("invalid expression type")
	}
}

func (r *Resolver) resolveBlockStmt(stmt *ast.BlockStatement) {
	r.beginScope()
	r.Resolve(stmt.Statements)
	r.endScope()
}

func (r *Resolver) resolveExpressionStmt(s *ast.ExpressionStatement) {
	r.ResolveExpression(s.Expr)
}

func (r *Resolver) resolvePrintStmt(s *ast.PrintStatement) {
	r.ResolveExpression(s.Expr)
}

func (r *Resolver) resolveVarStmt(s *ast.VarStatement) {
	r.declare(s.Name)
	if s.Initializer != nil {
		r.ResolveExpression(s.Initializer)
	}
	r.define(s.Name)
}

func (r *Resolver) resolveIfStmt(s *ast.IfStatement) {
	r.ResolveExpression(s.Condition)
	r.resolveStatement(s.ThenBranch)
	if s.ElseBranch != nil {
		r.resolveStatement(s.ElseBranch)
	}
}

func (r *Resolver) resolveWhileStmt(s *ast.WhileStatement) {
	r.ResolveExpression(s.Condition)
	r.resolveStatement(s.Body)
}

func (r *Resolver) resolveFunStmt(s *ast.FunStatement) {
	r.declare(s.Name)
	r.define(s.Name)

	r.resolveFunction(&s.Function, function)
}

func (r *Resolver) resolveReturnStmt(s *ast.ReturnStatement) {
	if r.currentFunction == notFunction {
		r.errors.ErrorAt(s.ReturnKeyword, "Can't return from top-level code.")
		return
	}
	if s.Value != nil {
		if r.currentFunction == initializer {
			r.errors.ErrorAt(s.ReturnKeyword, "Can't return value from initializer.")
			return
		}
		r.ResolveExpression(s.Value)
	}
}

func (r *Resolver) resolveClassStmt(s *ast.ClassStatement) {
	enclosingClass := r.currentClass
	r.currentClass = class

	r.declare(s.Name)
	r.define(s.Name)

	if s.Superclass != nil {
		r.currentClass = subclass
		if s.Name.Lexeme == s.Superclass.Name.Lexeme {
			r.errors.ErrorAt(s.Superclass.Name, "A class can't inherit from itself.")
		}

		r.resolveVariableExpr(s.Superclass)
	}

	r.beginScope()
	scope, _ := r.scopes.Peek()
	scope["this"] = true
	if r.currentClass == subclass {
		// A super expression binds its method to this same receiver.
		scope["super"] = true
	}

	for _, m := range s.Methods {
		kind := method
		if !m.IsStatic && m.Name.Lexeme == "init" {
			kind = initializer
		}
		r.resolveFunction(&m.Function, kind)
	}

	r.endScope()
	r.currentClass = enclosingClass
}

func (r *Resolver) resolveGroupingExpr(e *ast.GroupingExpression) {
	r.ResolveExpression(e.Expr)
}

func (r *Resolver) resolveBinaryExpr(e *ast.BinaryExpression) {
	r.ResolveExpression(e.Left)
	r.ResolveExpression(e.Right)
}

func (r *Resolver) resolveUnaryExpr(e *ast.UnaryExpression) {
	r.ResolveExpression(e.Operand)
}

func (r *Resolver) resolveConditionalExpr(e *ast.ConditionalExpression) {
	r.ResolveExpression(e.Condition)
	r.ResolveExpression(e.Then)
	if e.Else != nil {
		r.ResolveExpression(e.Else)
	}
}

func (r *Resolver) resolveVariableExpr(e *ast.VariableExpression) {
	if !r.scopes.IsEmpty() {
		scope, _ := r.scopes.Peek()
		defined, ok := scope[e.Name.Lexeme]
		if ok && !defined {
			r.errors.ErrorAt(e.Name, "Can't read local variable in its own initializer.")
		}
	}

	r.resolveLocal(e, e.Name)
}

func (r *Resolver) resolveAssignmentExpr(e *ast.AssignmentExpression) {
	r.ResolveExpression(e.Value)
	r.resolveLocal(e, e.Name)
}

func (r *Resolver) resolveLogicalExpr(e *ast.LogicalExpression) {
	r.ResolveExpression(e.Left)
	r.ResolveExpression(e.Right)
}

func (r *Resolver) resolveCallExpr(e *ast.CallExpression) {
	r.ResolveExpression(e.Callee)
	for _, arg := range e.Arguments {
		r.ResolveExpression(arg)
	}
}

func (r *Resolver) resolveGetExpr(e *ast.GetExpression) {
	r.ResolveExpression(e.Object)
}

func (r *Resolver) resolveSetExpr(e *ast.SetExpression) {
	r.ResolveExpression(e.Object)
	r.ResolveExpression(e.Value)
}

func (r *Resolver) resolveThisExpr(e *ast.ThisExpression) {
	if r.currentClass == notClass {
		r.errors.ErrorAt(e.Keyword, "Can't use 'this' outside of a class")
		return
	}
	r.resolveLocal(e, e.Keyword)
}

func (r *Resolver) beginScope() {
	r.scopes.Push(make(map[string]bool))
}

func (r *Resolver) endScope() {
	r.scopes.Pop()
}

func (r *Resolver) declare(name token.Token) {
	scope, ok := r.scopes.Peek()
	if !ok {
		return
	}

	_, contains := scope[name.Lexeme]
	if contains {
		r.errors.ErrorAt(name, "Already a variable with this name in this scope.")
	}

	scope[name.Lexeme] = false
}

func (r *Resolver) define(name token.Token) {
	scope, ok := r.scopes.Peek()
	if !ok {
		return
	}

	scope[name.Lexeme] = true
}

func (r *Resolver) resolveLocal(e ast.Expression, name token.Token) {
	for i := r.scopes.Len() - 1; i >= 0; i-- {
		scope := r.scopes.Items[i]
		_, contains := scope[name.Lexeme]
		if contains {
			r.interpreter.Resolve(e, r.scopes.Len()-1-i)
			return
		}
	}

}

func (r *Resolver) resolveFunction(fn *ast.FunExpression, kind functionKind) {
	enclosingFunction := r.currentFunction
	r.currentFunction = kind

	r.beginScope()

	for _, param := range fn.Params {
		r.declare(param)
		r.define(param)
	}

	r.Resolve(fn.Body)
	r.endScope()

	r.currentFunction = enclosingFunction
}
