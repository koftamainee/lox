package interpreter

import (
	"fmt"
	"github.com/koftamainee/lox/glox/internal/token"
)

type loxClass struct {
	*loxInstance
	owner      *loxClass
	visibility map[string]bool
	name       string
	methods    map[string]loxFunction
	superclass *loxClass
}

func NewClass(name string, methods, staticMethods map[string]loxFunction, superclass *loxClass) *loxClass {
	metaclass := &loxClass{name: name + " metaclass", methods: staticMethods}
	if superclass != nil {
		metaclass.superclass = superclass.loxInstance.class
	}
	class := &loxClass{loxInstance: NewInstance(metaclass), name: name, methods: methods, superclass: superclass}
	for _, side := range []*loxClass{class, metaclass} {
		side.owner = class
		side.visibility = make(map[string]bool)
	}
	return class
}

func (c *loxClass) Get(name token.Token, caller *loxClass) (any, error) {
	return c.getProperty(name, c, caller)
}

func (c *loxClass) FindMethod(name string) (loxFunction, bool) {
	if declaring := c.memberClass(name); declaring != nil {
		method, ok := declaring.methods[name]
		return method, ok
	}
	return loxFunction{}, false
}

func (c *loxClass) memberClass(name string) *loxClass {
	for current := c; current != nil; current = current.superclass {
		if _, declared := current.visibility[name]; declared {
			return current
		}
	}
	return nil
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
