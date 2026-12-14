package main

import "fmt"

func Calc(a int, op string, b int) (result int, err error) {
	defer func() {
		if r := recover(); r != nil {
			result = 0
			err = fmt.Errorf(
				"%d %s %d -> error: calc %d %s %d: %v",
				a, op, b, a, op, b, r,
			)
		}
	}()

	switch op {
	case "+":
		result = a + b

	case "-":
		result = a - b

	case "*":
		result = a * b

	case "/":
		result = a / b

	case "%":
		result = a % b

	case "^":
		if b < 0 {
			panic("negative expanent")
		}

		result = 1

		for i := 0; i < b; i++ {
			result *= a
		}

	default:
		panic(fmt.Sprintf("unknown operator %q", op))
	}

	return result, nil
}

func main() {
	operations := []struct {
		a  int
		op string
		b  int
	}{
		{7, "+", 5},
		{7, "-", 12},
		{7, "*", 6},
		{7, "/", 2},
		{7, "/", 0},
		{7, "%", 0},
		{2, "^", 10},
		{2, "^", -1},
		{7, "?", 5},
	}

	for _, operation := range operations {
		result, err := Calc(
			operation.a,
			operation.op,
			operation.b,
		)

		if err != nil {
			fmt.Println(err)
		} else {
			fmt.Println(operation.a, operation.op, operation.b, " = ", result)
		}
	}

	fmt.Println("calculator still running")
}
