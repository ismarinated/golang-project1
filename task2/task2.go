package main

import (
	"bufio"
	"fmt"
	"os"
	"sort"
)

type dict struct {
	key string
	value int
}

func search_for_key(dicts *[]dict, key string) (bool, int) {
	for idx, dict := range *dicts {
		if dict.key == key { return true, idx }
	}

	return false, -1
}

func get_dicts(line string) (dicts []dict) {
	var word []rune

	for i := 0; i < len(line); i++ {
		if line[i] != ' ' && line[i] != '\n' {
			word = append(word, rune(line[i]))
		} else {
			var check bool
			var idx int
			
			check, idx = search_for_key(&dicts, string(word))
			if !check {
				dicts = append(dicts, dict{string(word), 1})
			} else { dicts[idx].value++ }

			word = []rune {}
		}
	}

	return
}

func sort_dicts(dicts []dict) {
	sort.Slice(dicts, func(i, j int) bool {
		if dicts[i].value == dicts[j].value {
			return dicts[i].key < dicts[j].key
		}
		return dicts[i].value > dicts[j].value
	})
}

func handle_input() {
	in := bufio.NewReader(os.Stdin)
	line, _ := in.ReadString('\n')
	
	if line == "\n" {
		fmt.Println()
	} else {
		var k int
		fmt.Fscan(in, &k)
	
		var dicts = get_dicts(line)
		sort_dicts(dicts)
	
		if k <= len(dicts) {
			for i := 0; i < k; i++ {
				if i != k - 1 {
					fmt.Print(dicts[i].key, " ")
				} else { fmt.Print(dicts[i].key, "\n") }
			}
		} else {
			for i := range dicts {
				if i != len(dicts) - 1 {
					fmt.Print(len(dicts[i].key), " ")
				} else { fmt.Print(len(dicts[i].key), "\n") }
			}
		}
	}
}

func main() {
	handle_input()
}