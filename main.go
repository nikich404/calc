package main

import (
	"fmt"

	"example/calc"
)

type MultiplyOperation struct{}

func (op MultiplyOperation) Name() string { return "*" }
func (op MultiplyOperation) Arity() int   { return 2 }
func (op MultiplyOperation) Apply(args []float64) (float64, error) {
	return args[0] * args[1], nil
}

func main() {
	c := calc.NewCalc()

	// Базовые операции уже внутри
	result, err := c.Calculate("+", 2, 3)
	fmt.Println("2 + 3 =", result, err) // 5, nil

	result, err = c.Calculate("/", 10, 2)
	fmt.Println("10 / 2 =", result, err) // 5, nil

	// Проверим обработку ошибки — деление на ноль
	result, err = c.Calculate("/", 10, 0)
	fmt.Println("10 / 0 =", result, err) // 0, "деление на ноль"

	// Проверим неизвестную операцию
	result, err = c.Calculate("^", 2, 3)
	fmt.Println("2 ^ 3 =", result, err) // 0, "неизвестная операция: ^"

	// А ТЕПЕРЬ регистрируем СВОЮ операцию, написанную снаружи пакета calc
	c.Register(MultiplyOperation{})

	result, err = c.Calculate("*", 4, 5)
	fmt.Println("4 * 5 =", result, err) // 20, nil
}
