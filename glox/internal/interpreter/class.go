package interpreter

import "fmt"

type loxClass struct {
	name    string
	methods map[string]loxFunction
}

func NewClass(name string, methods map[string]loxFunction) *loxClass {
	return &loxClass{name: name, methods: methods}
}

func (c *loxClass) FindMethod(name string) (loxFunction, bool) {
	method, ok := c.methods[name]
	return method, ok
}

func (c *loxClass) String() string {
	return fmt.Sprintf("%s class", c.name)
}

func (c *loxClass) Call(interpreter *Interpreter, args []any) (any, error) {
	instance := NewInstance(c)
	initializer, found := c.FindMethod("init")
	if found {
		_, err := initializer.Bind(instance).Call(interpreter, args)
		if err != nil {
			return nil, err
		}
	}
	return instance, nil
}

func (c *loxClass) Arity() int {
	initializer, found := c.FindMethod("init")
	if found {
		return initializer.Arity()
	}
	return 0
}
