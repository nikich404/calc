package calc

import "errors"

type AddOperation struct{}

func (op AddOperation) Name() string {
	return "+"
}

func (op AddOperation) Arity() int {
	return 2
}

func (op AddOperation) Apply(args []float64) (float64, error) {
	if len(args) != op.Arity() {
		return 0, errors.New("операция + требует ровно 2 аргумента")
	}
	return args[0] + args[1], nil

}

type DivideOperation struct{}

func (d DivideOperation) Name() string {
	return "/"
}

func (d DivideOperation) Arity() int {
	return 2
}

func (d DivideOperation) Apply(args []float64) (float64, error) {
	if len(args) != d.Arity() {
		return 0, errors.New("операция / требует ровно 2 аргумента")
	}

	if args[1] == 0 {
		return 0, errors.New("деление на 0 запрещено")
	}
	return args[0] / args[1], nil

}
