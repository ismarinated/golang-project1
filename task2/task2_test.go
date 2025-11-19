package main

import (
	"bytes"
	"io"
	"os"
	"testing"
)

func capture_std_out(f func(), line string) string {
	old_in := os.Stdin
	old_out := os.Stdout
	
	r_in, w_in, _ :=  os.Pipe()
	r_out, w_out, _ := os.Pipe()

	w_in.WriteString(line)
	w_in.Close()

	os.Stdin = r_in
	os.Stdout = w_out

	f()

	w_out.Close()
	var buf bytes.Buffer
	io.Copy(&buf, r_out)

	os.Stdin = old_in
	os.Stdout = old_out

	return buf.String()
}

func TestKLessThanWords(t *testing.T) {
	var tests = []struct {
		name, line, expected string
	}{
		{
			"test1",
			"a b c c c c c c a a a a a b b b b b b ddddddd ddd d d d d d d d d d d\n5\n",
			"d b a c ddd\n",
		},
		{
			"test2",
			"aa bb cc aa cc cc cc aa ab ac bb\n3\n",
			"cc aa bb\n",
		},
		{
			"test3",
			"qwe qwe qwerty tty tty tty t ty ty we e e tyty ty\n4\n",
			"tty ty e qwe\n",
		},
		{
			"test4",
			"qwe qwe qwerty tty tty tty t ty ty we e e tyty ty\n0\n",
			"",
		},
		{
			"test5",
			"a a a a a b b b b b\n2\n",
			"a b\n",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			output := capture_std_out(main, test.line)
			if output != test.expected { t.Errorf("Expected: %s\nActual: %s\n", test.expected, output) }
		})
	}
}

func TestEmptyList(t *testing.T) {
	line := "\n"
	output := capture_std_out(main, line)

	expected := "\n"
	if output != expected {
		t.Errorf("Expected: %s\nGot: %s", expected, output)
	}
}

func TestKMoreThanWords(t *testing.T) {
	var tests = []struct {
		name, line, expected string
	}{
		{
			"test1",
			"a b c c c c c c a a a a a b b b b b b ddddddd ddd d d d d d d d d d d\n20\n",
			"1 1 1 1 3 7\n",
		},
		{
			"test2",
			"a a a a a a a b b b b b\n3\n",
			"1 1\n",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			output := capture_std_out(main, test.line)
			if output != test.expected { t.Errorf("Expected: %s\nActual: %s\n", test.expected, output) }
		})
	}
}