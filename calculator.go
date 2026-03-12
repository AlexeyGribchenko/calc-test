package calculator

import (
	"errors"
	"fmt"
)

type Calculator struct {
	operands  []float64
	operation string
	result    float64
}

func NewCalculator() *Calculator {
	return &Calculator{
		operands: make([]float64, 0),
	}
}

func (c *Calculator) EnterNumber(num float64) {
	c.operands = append(c.operands, num)
}

func (c *Calculator) PerformOperation(op string) error {
	c.operation = op

	if len(c.operands) < 2 {
		return errors.New("недостаточно операндов для операции")
	}

	a, b := c.operands[0], c.operands[1]

	switch op {
	case "сложение":
		c.result = a + b
	case "вычитание":
		c.result = a - b
	case "умножение":
		c.result = a * b
	case "деление":
		if b == 0 {
			return errors.New("деление на ноль невозможно")
		}
		c.result = a / b
	default:
		return fmt.Errorf("неизвестная операция: %s", op)
	}

	return nil
}

func (c *Calculator) GetResult() float64 {
	return c.result
}

func (c *Calculator) Clear() {
	c.operands = make([]float64, 0)
	c.operation = ""
	c.result = 0
}
