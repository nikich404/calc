package calc

import "errors"

type Calculator struct {
	operations map[string]Operation
}

func NewCalc() *Calculator {
	c := &Calculator{
		operations: make(map[string]Operation),
	}

	c.Register(AddOperation{})
	c.Register(DivideOperation{})

	return c
}

func (c *Calculator) Register(op Operation) {
	c.operations[op.Name()] = op
}

func (c *Calculator) Calculate(opName string, args ...float64) (float64, error) {
	op, exists := c.operations[opName]
	if !exists {
		return 0, errors.New("нет такой операции ")
	}
	return op.Apply(args)
}
