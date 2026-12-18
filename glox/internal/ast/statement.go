package ast

import "github.com/koftamainee/lox/glox/internal/token"

type Statement interface {
	statementImpl()
}

type ExpressionStatement struct {
	Expr Expression
}

type PrintStatement struct {
	Expr Expression
}

type VarStatement struct {
	Name        token.Token
	Initializer Expression
}

type FunStatement struct {
	Public   bool
	IsStatic bool
	Name     token.Token
	Function FunExpression
}

type BlockStatement struct {
	Statements []Statement
}

type IfStatement struct {
	Condition  Expression
	ThenBranch Statement
	ElseBranch Statement
}

type WhileStatement struct {
	Condition Expression
	Body      Statement
}

type BreakStatement struct{}

type ReturnStatement struct {
	ReturnKeyword token.Token
	Value         Expression
}

type FieldDeclaration struct {
	Name             token.Token
	IsStatic, Public bool
}

type ClassStatement struct {
	Fields     []FieldDeclaration
	Name       token.Token
	Methods    []FunStatement
	Superclass *VariableExpression
}

func (e *ExpressionStatement) statementImpl() {}
func (e *PrintStatement) statementImpl()      {}
func (e *VarStatement) statementImpl()        {}
func (e *BlockStatement) statementImpl()      {}
func (e *IfStatement) statementImpl()         {}
func (e *WhileStatement) statementImpl()      {}
func (e *BreakStatement) statementImpl()      {}
func (e *FunStatement) statementImpl()        {}
func (e *ReturnStatement) statementImpl()     {}
func (e *ClassStatement) statementImpl()      {}
