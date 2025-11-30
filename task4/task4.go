package main

import (
	"bufio"
	"fmt"
	"os"
	"sort"
)

type UserNotFoundError struct {}
type NotOperationError struct {}
type InvalidDateError struct {}

func (err UserNotFoundError) Error() string {
	return "user not found"
}
func (err NotOperationError) Error() string {
	return "not an operation"
}
func (err InvalidDateError) Error() string {
	return "invalid date"
}

type visit struct {
	doctor string
	date string
}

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

func to_lower(line string) string {
	runes := []rune(line)

	for i := 0; i < len(runes); i++ {
		if runes[i] >= 'A' && runes[i] <= 'Z' { runes[i] = runes[i] + ('a' - 'A') }
	}

	return string(runes)
}

func check_date(line string) bool {
	runes := []rune(line)

	if len(runes) == 10 && is_digit(runes[0]) &&
		is_digit(runes[1]) &&
		is_digit(runes[2]) &&
		is_digit(runes[3]) &&
		runes[4] == '-' &&
		is_digit(runes[5]) &&
		is_digit(runes[6]) &&
		runes[7] == '-' &&
		is_digit(runes[8]) &&
		is_digit(runes[9]) { return true } else { return false }
}

func save(history map[string][]visit, in *bufio.Reader) {
	fmt.Print("Patient: ")
	name, _ := in.ReadString('\n')

	fmt.Print("Doctor: ")
	doctor, _ := in.ReadString('\n')

	var date string
	var flag int
	for flag == 0 {
		flag = 1

		fmt.Print("Date: ")
		date, _ = in.ReadString('\n')

		if date != "\n" && !check_date(trim(date)) {
			flag = 0
			err := InvalidDateError {}
			fmt.Printf("Error: %s, try again (format: YYYY-MM-DD)\n", err.Error())
		} else if date == "\n" { flag = 2 }
	}

	if flag == 1 && name != "" && doctor != "" {
		history[trim(name)] = append(history[trim(name)], visit{trim(doctor), trim(date)})
	}
}

func get_history(history map[string][]visit, in *bufio.Reader) {
	var name string
	var flag bool

	for !flag {
		fmt.Print("Patient: ")
		flag = true
		name, _ = in.ReadString('\n')

		if visit, ok := history[trim(name)]; ok {
			for i := 0; i < len(visit); i++ {
				fmt.Printf("%s %s\n", visit[i].doctor, visit[i].date)
			}
		} else if name == "\n" { flag = true } else {
			flag = false
			err := UserNotFoundError {}
			fmt.Printf("Error: %s, try again\n", err.Error())
		}
	}
}

func get_latest_date(dates []string) string {	
	type lines struct {
		line string
		num int
	}
	nums := []lines {}

	for i := 0; i < len(dates); i++ {
		nums = append(nums, lines{dates[i], 0})
		runes := []rune(dates[i])
		for j := 0; j < len(runes); j++ {
			if is_digit(runes[j]) && i == 0 {
				nums[i].num = get_digit(runes[j])
			} else if is_digit(runes[j]) && i > 0 {
				nums[i].num *= 10
				nums[i].num += get_digit(runes[j])
			}
		}
	}

	sort.Slice(nums, func(i, j int) bool {
		return nums[i].num > nums[j].num
	})

	return nums[0].line
}

func get_last_visit(history map[string][]visit, in *bufio.Reader) {
	var flag int
	for flag == 0 {
		flag = 1

		fmt.Printf("Patient: ")
		name, _ := in.ReadString('\n')

		if name == "\n" { flag = 2 } else {
			if visits, ok := history[trim(name)]; ok {
				fmt.Printf("Doctor: ")
				doctor, _ := in.ReadString('\n')

				dates := []string {}
				for i := 0; i < len(visits); i++ {
					if visits[i].doctor == trim(doctor) {
						dates = append(dates, visits[i].date)
					}
				}

				if len(dates) > 0 {
					flag = 2
					fmt.Println(get_latest_date(dates))
				}
			} else {
				err := UserNotFoundError {}
				fmt.Printf("Error: %s, try again\n", err.Error())
			}
		}
	}
}

func trim(line string) string {
	runes := []rune(line)

	for i := 0; i < len(runes); i++ {
		if runes[i] != ' ' {
			runes = runes[i:]
			break
		}
	}

	for i := len(runes) - 1; i >= 0; i-- {
		if runes[i] != ' ' && runes[i] != '\n' {
			runes = runes[:i+1]
			break
		}
	}

	return string(runes)
}

func handle_input() {
	var history = map[string][]visit {}
	var flag bool
	
	for !flag {
		fmt.Print("Command input: ")

		in := bufio.NewReader(os.Stdin)
		operation, _ := in.ReadString('\n')

		switch (to_lower(trim(operation))) {
			case "save" : save(history, in)
			case "gethistory" : get_history(history, in)
			case "getlastvisit" : get_last_visit(history, in)
			case "\n" : flag = true
			default :
				err := NotOperationError {}
				fmt.Printf("Error: %s, try again (commands: Save, GetHistory, GetLastVisit)\n", err.Error())
		}
	}
}

func main() {
	handle_input()
}