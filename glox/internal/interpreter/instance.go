package interpreter

import (
	"fmt"

	"github.com/koftamainee/lox/glox/internal/token"
)

type LoxInstance struct {
	class *LoxClass

	fields map[string]any
}

func NewInstance(class *LoxClass) *LoxInstance {
	return &LoxInstance{class: class, fields: make(map[string]any)}
}

func (i *LoxInstance) String() string {
	return fmt.Sprintf("%s instance", i.class.name)
}

func (i *LoxInstance) Get(name token.Token) (any, error) {
	property, ok := i.fields[name.Lexeme]
	if !ok {
		method, ok := i.class.FindMethod(name.Lexeme)
		if ok {
			return method, nil
		}

		return nil, RuntimeError{Token: name, Msg: fmt.Sprintf("Undefined property '%s'", name.Lexeme)}
	}

	return property, nil
}

func (i *LoxInstance) Set(name token.Token, value any) {
	i.fields[name.Lexeme] = value
}
