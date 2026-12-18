package interpreter

import (
	"fmt"

	"github.com/koftamainee/lox/glox/internal/token"
)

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

func (i *loxInstance) Get(name token.Token) (any, error) {
	property, ok := i.fields[name.Lexeme]
	if !ok {
		method, ok := i.class.FindMethod(name.Lexeme)
		if ok {
			return method.Bind(i), nil
		}

		return nil, RuntimeError{Token: name, Msg: fmt.Sprintf("Undefined property '%s'", name.Lexeme)}
	}

	return property, nil
}

func (i *loxInstance) Set(name token.Token, value any) {
	i.fields[name.Lexeme] = value
}
