package main

import "fmt"

func Calc(a int, op string, b int) (result int, err error) {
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
		{2, "^", 10},
	}

	for _, operation := range operations {
		result, err := Calc(
			operation.a,
			operation.op,
			operation.b,
		)

		if err != nil {
			fmt.Println("Error: ", err)
		} else {
			fmt.Println(operation.a, operation.op, operation.b, " = ", result)
		}
	}
}
