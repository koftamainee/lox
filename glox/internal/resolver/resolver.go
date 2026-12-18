package resolver

import (
	"github.com/koftamainee/lox/glox/internal/ast"
	"github.com/koftamainee/lox/glox/internal/data"
	errrp "github.com/koftamainee/lox/glox/internal/error"
	"github.com/koftamainee/lox/glox/internal/interpreter"
	"github.com/koftamainee/lox/glox/internal/token"
)

type functionKind int

const (
	none functionKind = iota
	function
	method
)

type Resolver struct {
	interpreter     interpreter.Interpreter
	scopes          data.Stack[map[string]bool]
	errors          errrp.ErrorReporter
	currentFunction functionKind
}

func New(interpreter interpreter.Interpreter, errors errrp.ErrorReporter) Resolver {
	return Resolver{interpreter: interpreter, errors: errors, currentFunction: none}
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

func (r *Resolver) resolveExpression(expr ast.Expression) {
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
		r.resolveFunExpr(e)
	case *ast.GetExpression:
		r.resolveGetExpr(e)
	case *ast.SetExpression:
		r.resolveSetExpr(e)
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
	r.resolveExpression(s.Expr)
}

func (r *Resolver) resolvePrintStmt(s *ast.PrintStatement) {
	r.resolveExpression(s.Expr)
}

func (r *Resolver) resolveVarStmt(s *ast.VarStatement) {
	r.declare(s.Name)
	if s.Initializer != nil {
		r.resolveExpression(s.Initializer)
	}
	r.define(s.Name)
}

func (r *Resolver) resolveIfStmt(s *ast.IfStatement) {
	r.resolveExpression(s.Condition)
	r.resolveStatement(s.ThenBranch)
	if s.ElseBranch != nil {
		r.resolveStatement(s.ElseBranch)
	}
}

func (r *Resolver) resolveWhileStmt(s *ast.WhileStatement) {
	r.resolveExpression(s.Condition)
	r.resolveStatement(s.Body)
}

func (r *Resolver) resolveFunStmt(s *ast.FunStatement) {
	r.declare(s.Name)
	r.define(s.Name)

	r.resolveFunction(s, function)
}

func (r *Resolver) resolveReturnStmt(s *ast.ReturnStatement) {
	if r.currentFunction == none {
		r.errors.ErrorAt(s.ReturnKeyword, "Can't return from top-level code.")
	}
	if s.Value != nil {
		r.resolveExpression(s.Value)
	}
}

func (r *Resolver) resolveClassStmt(s *ast.ClassStatement) {
	r.declare(s.Name)
	r.define(s.Name)

	for _, m := range s.Methods {
		r.resolveFunction(&m, method)
	}
}

func (r *Resolver) resolveGroupingExpr(e *ast.GroupingExpression) {
	r.resolveExpression(e.Expr)
}

func (r *Resolver) resolveBinaryExpr(e *ast.BinaryExpression) {
	r.resolveExpression(e.Left)
	r.resolveExpression(e.Right)
}

func (r *Resolver) resolveUnaryExpr(e *ast.UnaryExpression) {
	r.resolveExpression(e.Operand)
}

func (r *Resolver) resolveConditionalExpr(e *ast.ConditionalExpression) {
	r.resolveExpression(e.Condition)
	r.resolveExpression(e.Then)
	if e.Else != nil {
		r.resolveExpression(e.Else)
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
	r.resolveExpression(e.Value)
	r.resolveLocal(e, e.Name)
}

func (r *Resolver) resolveLogicalExpr(e *ast.LogicalExpression) {
	r.resolveExpression(e.Left)
	r.resolveExpression(e.Right)
}

func (r *Resolver) resolveCallExpr(e *ast.CallExpression) {
	r.resolveExpression(e.Callee)
	for _, arg := range e.Arguments {
		r.resolveExpression(arg)
	}
}

func (r *Resolver) resolveFunExpr(e *ast.FunExpression) {
	enclosingFunction := r.currentFunction
	r.currentFunction = function

	r.Resolve(e.Body)

	r.currentFunction = enclosingFunction
}

func (r *Resolver) resolveGetExpr(e *ast.GetExpression) {
	r.resolveExpression(e.Object)
}

func (r *Resolver) resolveSetExpr(e *ast.SetExpression) {
	r.resolveExpression(e.Object)
	r.resolveExpression(e.Value)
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

func (r *Resolver) resolveFunction(st *ast.FunStatement, kind functionKind) {
	enclosingFunction := r.currentFunction
	r.currentFunction = kind

	r.beginScope()

	for _, param := range st.Function.Params {
		r.declare(param)
		r.define(param)
	}

	r.Resolve(st.Function.Body)
	r.endScope()

	r.currentFunction = enclosingFunction
}
