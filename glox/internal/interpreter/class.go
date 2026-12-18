package interpreter

import "fmt"

type LoxClass struct {
	name    string
	methods map[string]loxFunction
}

func NewClass(name string, methods map[string]loxFunction) *LoxClass {
	return &LoxClass{name: name, methods: methods}
}

func (c *LoxClass) FindMethod(name string) (loxFunction, bool) {
	method, ok := c.methods[name]
	return method, ok
}

func (c *LoxClass) String() string {
	return fmt.Sprintf("%s class", c.name)
}

func (c *LoxClass) Call(interpreter *Interpreter, args []any) (any, error) {
	return NewInstance(c), nil
}

func (c *LoxClass) Arity() int {
	return 0
}
