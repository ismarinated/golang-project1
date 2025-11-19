package main

import (
	"bufio"
	"fmt"
	"os"
)

func is_digit(c rune) bool {
	if c >= '0' && c <= '9' { return true } else { return false } 
}

func get_digit(c rune) (digit int) {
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

func handle_slice(line string, seq *[]int) bool {
	var num int
	var flag = true

	for i := 0; i < len(line); i++ {
		if is_digit(rune(line[i])) && (i == 0 || flag) {
			num = get_digit(rune(line[i]))
			flag = false
		} else if is_digit(rune(line[i])) && i > 0 {
			num *= 10
			num += get_digit(rune(line[i]))
		} else if !flag && (line[i] == ' ' || line[i] == '\n') { 
			*seq = append(*seq, num)
			flag = true
		} else if !is_digit(rune(line[i])) {
			*seq = []int {}
			return false
		}
	}

	return true
}

func handle_line() (line string, flag bool) {
	in := bufio.NewReader(os.Stdin)
	line, _ = in.ReadString('\n')

	if line == "\n" { flag = false } else { flag = true }

	return
}

func find_intersection(seq1, seq2 *[]int) {
	var res []int

	for i := 0; i < len(*seq1); i++ {
		for j := 0; j < len(*seq2); j++ {
			if (*seq1)[i] == (*seq2)[j] {
				res = append(res, (*seq1)[i])
				break
			}
		}
	}

	if len(res) == 0 {
		fmt.Println("Empty intersection")
	} else {
		for i := 0; i < len(res) - 1; i++ { fmt.Printf("%d ", res[i]) }
		fmt.Println(res[len(res) - 1])
	}
}

func main() {
	var line1, line2 string
	var seq1, seq2 []int
	var flag bool

	line1, flag = handle_line()
	if flag && handle_slice(line1, &seq1) {
		line2, flag = handle_line()
		if flag && handle_slice(line2, &seq2) {
			find_intersection(&seq1, &seq2)
		} else { fmt.Println("Invalid input") }
	} else { fmt.Println("Invalid input") }
}