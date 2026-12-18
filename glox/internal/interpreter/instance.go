package interpreter

import (
	"fmt"

	"github.com/koftamainee/lox/glox/internal/token"
)

type loxObject interface {
	Get(token.Token, *loxClass) (any, error)
	Set(token.Token, any, *loxClass) error
}

type loxInstance struct {
	class *loxClass

	fields map[string]any
}

func NewInstance(class *loxClass) *loxInstance {
	return &loxInstance{class: class, fields: make(map[string]any)}
}

func (i *loxInstance) String() string {
	return fmt.Sprintf("%s instance", i.class.name)
}

func (i *loxInstance) Get(name token.Token, caller *loxClass) (any, error) {
	return i.getProperty(name, i, caller)
}

func (i *loxInstance) getProperty(name token.Token, receiver loxObject, caller *loxClass) (any, error) {
	if err := i.checkAccess(name, caller); err != nil {
		return nil, err
	}
	property, ok := i.fields[name.Lexeme]
	if !ok {
		method, ok := i.class.FindMethod(name.Lexeme)
		if ok {
			return method.Bind(receiver), nil
		}

		if i.class.memberClass(name.Lexeme) != nil {
			return nil, nil
		}
		return nil, RuntimeError{Token: name, Msg: fmt.Sprintf("Undefined property '%s'", name.Lexeme)}
	}

	return property, nil
}

func (i *loxInstance) Set(name token.Token, value any, caller *loxClass) error {
	if err := i.checkAccess(name, caller); err != nil {
		return err
	}
	i.fields[name.Lexeme] = value
	return nil
}

func (i *loxInstance) checkAccess(name token.Token, caller *loxClass) error {
	declaring := i.class.memberClass(name.Lexeme)
	if declaring == nil {
		declaring = i.class
	}
	if caller != declaring.owner && !declaring.visibility[name.Lexeme] {
		return RuntimeError{Token: name, Msg: fmt.Sprintf("Cannot access private member '%s'", name.Lexeme)}
	}
	return nil
}
