package main

import (
	"fmt"	
)

func add(x, y float64) float64 { return x + y }
func sub(x, y float64) float64 { return x - y }
func mul(x, y float64) float64 { return x * y }
func div(x, y float64) float64 { return x / y }

func make_operation(x, y float64, operator string) {
	var result float64
	switch(operator) {
		case "+" :
			result = add(x, y)
		case "-" : 
			result = sub(x, y)
		case "*" :
			result = mul(x, y)
		case "/" :
			result = div(x, y)
	}

	fmt.Println("Result:", result)
}

func is_digit(c rune) bool {
	if c >= '0' && c <= '9' { return true } else { return false }
}

func get_digit(c rune) (digit float64) {
	switch (c) {
		case '1' : digit = 1
		case '2' : digit = 2
		case '3' : digit = 3
		case '4' : digit = 4
		case '5' : digit = 5
		case '6' : digit = 6
		case '7' : digit = 7
		case '8' : digit = 8
		case '9' : digit = 9
		default : digit = 0
	}

	return
}

func operand_handler(input string, res *float64, loop_flag *bool) {
	var point int
	var flag bool

	rune_slice := []rune(input)
	for i := 0; i < len(rune_slice); i++ {
		if is_digit(rune_slice[i]) && i == 0 {
			*res = get_digit(rune_slice[i])
		} else if is_digit(rune_slice[i]) && i > 0 {
			*res *= 10
			*res += get_digit(rune_slice[i])
		} else if rune_slice[i] == '.' && !flag {
			point = i
			flag = true
		} else {
			*loop_flag = false
			fmt.Println("Invalid input, try again")
			break
		}
	}

	if flag {
		for len(input) - point > 1 {
			*res /= 10
			point++
		}
	}
}

func operator_handler(input string, loop_flag *bool) {
	switch(input) {
		case "+" : break
		case "-" : break
		case "*" : break
		case "/" : break
		default :
			*loop_flag = false
			fmt.Println("Invalid input, try again")
	}
}

func loop() {
	var flag bool

	var x_string, y_string, operator string
	var x, y float64

	for !flag {
		flag = true
		fmt.Print("First float operand: ")
		fmt.Scanln(&x_string)
		operand_handler(x_string, &x, &flag)
	}

	flag = false
	for !flag {
		flag = true
		fmt.Print("Operator (+, -, *, /): ")
		fmt.Scanln(&operator)
		operator_handler(operator, &flag)
	}

	flag = false
	for !flag {
		flag = true
		fmt.Print("Second float operand: ")
		fmt.Scanln(&y_string)
		operand_handler(y_string, &y, &flag)
	}

	make_operation(x, y, operator)
}

func main() {
	loop()
}